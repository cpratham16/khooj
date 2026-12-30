package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func handler(token string, unavailable func(context.Context) []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Request-ID", rand.Text())
		origins := r.Header.Values("Origin")
		if (r.Host != "127.0.0.1:8080" && r.Host != "127.0.0.1:5173") ||
			len(origins) > 1 || (len(origins) == 1 && origins[0] != "http://"+r.Host) {
			problem(w, r, 403, "forbidden", "Use the local workspace origin.")
			return
		}
		path := r.URL.EscapedPath()
		switch path {
		case "/api/v1/health", "/api/v1/live", "/api/v1/ready", "/api/v1/control/check":
		default:
			problem(w, r, 404, "not_found", "Unknown endpoint.")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			problem(w, r, 405, "method_not_allowed", "Use GET or HEAD.")
			return
		}
		if r.URL.RawQuery != "" {
			problem(w, r, 400, "invalid_query", "This endpoint takes no query parameters.")
			return
		}
		if path == "/api/v1/ready" {
			failed := append([]string{}, unavailable(r.Context())...)
			if token == "" {
				failed = append(failed, "controls")
			}
			status := "ready"
			if len(failed) > 0 {
				status = "degraded"
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			if r.Method != http.MethodHead {
				json.NewEncoder(w).Encode(struct {
					Status      string   `json:"status"`
					Unavailable []string `json:"unavailable"`
				}{status, failed})
			}
			return
		}
		body := `{"status":"ok"}`
		if path == "/api/v1/control/check" {
			if token == "" {
				problem(w, r, 503, "unconfigured", "Local controls are unavailable.")
				return
			}
			values := r.Header.Values("Authorization")
			scheme, value, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			if len(values) != 1 || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(value), []byte(token)) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				problem(w, r, 401, "unauthorized", "Provide a valid local bearer token.")
				return
			}
			body = `{"authorized":true}`
		}
		if r.Method != http.MethodHead {
			io.WriteString(w, body)
		}
	})
}

func problem(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		json.NewEncoder(w).Encode(map[string]any{"code": code, "message": message, "retryable": status == 503})
	}
}
