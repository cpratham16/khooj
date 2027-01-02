package fixture

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const Port = 8787

func (c *Corpus) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	if _, ok := c.index["http://"+r.Host+"/"]; !ok || r.URL.IsAbs() {
		http.Error(w, "Unknown fixture host", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(w, "Use GET or HEAD", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.RawQuery != "" || r.URL.ForceQuery {
		http.Error(w, "No query parameters allowed", http.StatusBadRequest)
		return
	}
	key := "http://" + r.Host + r.URL.EscapedPath()
	id, ok := c.index[key]
	if !ok {
		http.NotFound(w, r)
		return
	}
	page := c.manifest.Pages[id]
	if page.Status == 200 {
		h.Set("Content-Type", "text/html; charset=utf-8")
	} else {
		h.Set("Content-Type", "text/plain; charset=utf-8")
	}
	if page.Location != "" {
		h.Set("Location", page.Location)
	}
	h.Set("Content-Length", strconv.Itoa(page.Bytes))
	w.WriteHeader(page.Status)
	if r.Method == http.MethodGet && page.Bytes > 0 {
		w.Write(c.bodies[key])
	}
}

// Verify requests the complete manifest from a separate running fixture process.
func (c *Corpus) Verify(ctx context.Context) error { return c.verify(ctx, Port) }

func (c *Corpus) verify(ctx context.Context, port int) error {
	client := &http.Client{
		Transport:     &http.Transport{MaxResponseHeaderBytes: 16 << 10},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       3 * time.Second,
	}
	defer client.CloseIdleConnections()
	for _, page := range c.manifest.Pages {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			if err := verifyResponse(ctx, client, port, method, page); err != nil {
				return fmt.Errorf("%s %s: %w", method, page.URL, err)
			}
		}
	}
	return nil
}

func verifyResponse(ctx context.Context, client *http.Client, port int, method string, page Page) error {
	// Only the virtual Host header varies. No URL from the graph becomes a dial target.
	virtual, err := url.Parse(page.URL)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:"+strconv.Itoa(port)+virtual.EscapedPath(), nil)
	if err != nil {
		return err
	}
	req.Host = virtual.Host
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != page.Status {
		return fmt.Errorf("got status %d, want %d", resp.StatusCode, page.Status)
	}
	contentType := "text/plain; charset=utf-8"
	if page.Status == 200 {
		contentType = "text/html; charset=utf-8"
	}
	if resp.Header.Get("Content-Type") != contentType || resp.ContentLength != int64(page.Bytes) ||
		resp.Header.Get("Location") != page.Location || resp.Header.Get("Cache-Control") != "no-store" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" || resp.Header.Get("Content-Security-Policy") == "" {
		return fmt.Errorf("unexpected headers")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(page.Bytes+1)))
	if err != nil {
		return err
	}
	if method == http.MethodHead {
		if len(data) != 0 {
			return fmt.Errorf("unexpected HEAD body")
		}
	} else if len(data) != page.Bytes || fmt.Sprintf("%x", sha256.Sum256(data)) != page.SHA256 {
		return fmt.Errorf("body does not match manifest")
	}
	return nil
}
