package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeContract(t *testing.T) {
	var failed []string
	calls := 0
	api := handler(strings.Repeat("a", 64), func(context.Context) []string { calls++; return failed })
	for _, tc := range []struct {
		method, path string
		failed       []string
		status       int
		body         string
	}{
		{"GET", "health", nil, 200, `{"status":"ok"}`},
		{"GET", "live", []string{"postgres"}, 200, `{"status":"ok"}`},
		{"HEAD", "live", nil, 200, ""},
		{"GET", "ready", nil, 200, `{"status":"ready","unavailable":[]}`},
		{"GET", "ready", []string{"redis", "kafka"}, 503, `{"status":"degraded","unavailable":["redis","kafka"]}`},
		{"HEAD", "ready", []string{"postgres"}, 503, ""},
		{"GET", "ready", nil, 200, `{"status":"ready","unavailable":[]}`},
	} {
		failed = tc.failed
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest(tc.method, "http://127.0.0.1:8080/api/v1/"+tc.path, nil))
		if w.Code != tc.status || strings.TrimSpace(w.Body.String()) != tc.body || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Request-ID") == "" || w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
	if calls != 4 {
		t.Fatal("liveness must not access dependencies")
	}
}

func TestRouteGuards(t *testing.T) {
	api := handler("", func(context.Context) []string { t.Fatal("rejected request probed dependencies"); return nil })
	for _, path := range []string{"health", "live", "ready", "control/check"} {
		for _, tc := range []struct {
			method, query, host, origin string
			status                      int
		}{
			{"GET", "", "other.invalid", "", 403},
			{"GET", "", "127.0.0.1:8080", "null", 403},
			{"GET", "", "127.0.0.1:8080", "http://127.0.0.1:5173", 403},
			{"GET", "?token=private", "127.0.0.1:8080", "", 400},
			{"POST", "", "127.0.0.1:8080", "", 405},
			{"OPTIONS", "", "127.0.0.1:8080", "", 405},
		} {
			r := httptest.NewRequest(tc.method, "http://"+tc.host+"/api/v1/"+path+tc.query, nil)
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			api.ServeHTTP(w, r)
			if w.Code != tc.status || strings.Contains(w.Body.String(), "private") || w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("X-Content-Type-Options") != "nosniff" || (tc.status == 405 && w.Header().Get("Allow") != "GET, HEAD") {
				t.Errorf("%s %s: %d %s", tc.method, path, w.Code, w.Body.String())
			}
		}
	}
}

func TestMissingControlTokenDegradesReadiness(t *testing.T) {
	w := httptest.NewRecorder()
	handler("", func(context.Context) []string { return nil }).ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:8080/api/v1/ready", nil))
	if w.Code != 503 || strings.TrimSpace(w.Body.String()) != `{"status":"degraded","unavailable":["controls"]}` {
		t.Fatalf("readiness with controls disabled: %d %s", w.Code, w.Body.String())
	}
}
