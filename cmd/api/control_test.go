package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccess(t *testing.T) {
	token := strings.Repeat("a", 64)
	good := "Bearer " + token
	const path = "/api/v1/control/check"
	for _, tc := range []struct {
		name, method, path, auth, origin string
		status                           int
		code                             string
	}{
		{"authorized", "GET", path, good, "http://127.0.0.1:5173", 200, ""},
		{"missing", "GET", path, "", "", 401, "unauthorized"},
		{"incorrect", "GET", path, "Bearer " + strings.Repeat("b", 64), "", 401, "unauthorized"},
		{"scheme", "GET", path, "Basic " + token, "", 401, "unauthorized"},
		{"duplicate", "GET", path, good, "", 401, "unauthorized"},
		{"query", "GET", path + "?token=" + token, "", "", 400, "invalid_query"},
		{"host", "GET", path, good, "", 403, "forbidden"},
		{"origin", "GET", path, good, "https://other.invalid", 403, "forbidden"},
		{"duplicateOrigin", "GET", path, good, "http://127.0.0.1:8080", 403, "forbidden"},
		{"unconfigured", "GET", path, good, "", 503, "unconfigured"},
		{"method", "POST", path, good, "", 405, "method_not_allowed"},
		{"probeMethod", "DELETE", "/api/v1/health", "", "", 405, "method_not_allowed"},
		{"probeHost", "GET", "/api/v1/health", "", "", 403, "forbidden"},
		{"unknown", "GET", "/api/v1/unknown", "", "", 404, "not_found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "http://127.0.0.1:5173"+tc.path, nil)
			if tc.auth != "" {
				r.Header.Add("Authorization", tc.auth)
			}
			if tc.origin != "" {
				r.Header.Add("Origin", tc.origin)
			}
			configured := token
			switch tc.name {
			case "duplicate":
				r.Header.Add("Authorization", tc.auth)
			case "duplicateOrigin":
				r.Header.Add("Origin", "https://other.invalid")
			case "host", "probeHost":
				r.Host = "other.invalid:8080"
			case "unconfigured":
				configured = ""
			}
			w := httptest.NewRecorder()
			handler(configured, nil).ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Request-ID") == "" || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Access-Control-Allow-Origin") != "" || strings.Contains(w.Body.String(), token) {
				t.Fatalf("unexpected response: %d %v %s", w.Code, w.Header(), w.Body.String())
			}
			if tc.status == 401 && w.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("missing challenge")
			}
			if tc.status == 200 {
				if w.Body.String() != `{"authorized":true}` {
					t.Fatal(w.Body.String())
				}
				return
			}
			var body struct {
				Code, Message string
				Retryable     *bool
			}
			if json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Code != tc.code || body.Message == "" || body.Retryable == nil || *body.Retryable != (tc.status == 503) {
				t.Fatal(w.Body.String())
			}
		})
	}
}
func TestHead(t *testing.T) {
	for _, path := range []string{"/api/v1/health", "/api/v1/control/check"} {
		r := httptest.NewRequest(http.MethodHead, "http://127.0.0.1:8080"+path, nil)
		token := strings.Repeat("a", 64)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler(token, nil).ServeHTTP(w, r)
		if w.Code != 200 || w.Body.Len() != 0 {
			t.Errorf("HEAD %s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
