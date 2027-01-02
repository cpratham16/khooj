package fixture

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestServedCorpus(t *testing.T) {
	// A broken ambient proxy and resolver must never affect the fixture transport.
	t.Setenv("HTTP_PROXY", "http://proxy.invalid:8080")
	t.Setenv("NO_PROXY", "")
	original := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		t.Error("unexpected DNS query")
		return nil, net.ErrClosed
	}}
	defer func() { net.DefaultResolver = original }()
	for _, preset := range []string{"demo", "edge"} {
		t.Run(preset, func(t *testing.T) {
			c, err := Generate(preset, 42)
			if err != nil {
				t.Fatal(err)
			}
			s := httptest.NewServer(c)
			defer s.Close()
			addr := s.Listener.Addr().(*net.TCPAddr)
			if err := c.verify(t.Context(), addr.Port); err != nil {
				t.Fatal(err)
			}
			wrong, err := Generate(preset, 43)
			if err != nil {
				t.Fatal(err)
			}
			if wrong.verify(t.Context(), addr.Port) == nil {
				t.Fatal("accepted wrong dataset")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if c.verify(ctx, addr.Port) == nil {
				t.Fatal("ignored cancellation")
			}
		})
	}
}

func TestRequestBoundary(t *testing.T) {
	c, err := Generate("edge", 42)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, host, path string
		status             int
	}{
		{"GET", "fruit.khooj.test", "/", 200},
		{"GET", "other.invalid", "/", 403},
		{"GET", "127.0.0.1:8787", "/", 403},
		{"GET", "fruit.khooj.test:1234", "/", 403},
		{"GET", "fruit.khooj.test", "/api/v1/ready", 404},
		{"GET", "fruit.khooj.test", "/unknown", 404},
		{"GET", "fruit.khooj.test", "/p/%31", 404},
		{"GET", "fruit.khooj.test", "/p/1?next=other.invalid", 400},
		{"GET", "fruit.khooj.test", "/?", 400},
		{"POST", "fruit.khooj.test", "/", 405},
		{"OPTIONS", "go.khooj.test", "/", 405},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Host = tc.host
		w := httptest.NewRecorder()
		c.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("Location") != "" || strings.Contains(w.Body.String(), "other.invalid") {
			t.Errorf("%s %s%s got %d", tc.method, tc.host, tc.path, w.Code)
		}
		if w.Code == 405 && w.Header().Get("Allow") != "GET, HEAD" {
			t.Fatal("missing method policy")
		}
	}
}

func TestUnexpectedRedirect(t *testing.T) {
	c, err := Generate("edge", 42)
	if err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Location", "/outside")
		w.WriteHeader(302)
	}))
	defer s.Close()
	if c.verify(t.Context(), s.Listener.Addr().(*net.TCPAddr).Port) == nil || requests.Load() != 1 {
		t.Fatal("accepted or followed an unexpected redirect")
	}
}
