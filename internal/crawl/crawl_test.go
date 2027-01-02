package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"
	"testing"

	"github.com/cpratham16/khooj/internal/fixture"
)

func config(preset string, pages, depth int) Config {
	return Config{Preset: preset, Seed: 42, Roots: []string{"fruit", "wildlife", "go", "java"}, MaxPages: pages, MaxDepth: depth}
}

type noTransport struct{ t *testing.T }

func (n noTransport) RoundTrip(*http.Request) (*http.Response, error) {
	n.t.Fatal("unexpected outbound HTTP")
	return nil, errors.New("unexpected HTTP")
}

func TestFIFO(t *testing.T) {
	transport, resolver := http.DefaultTransport, net.DefaultResolver
	t.Cleanup(func() { http.DefaultTransport, net.DefaultResolver = transport, resolver })
	http.DefaultTransport = noTransport{t}
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		t.Error("unexpected DNS")
		return nil, errors.New("unexpected DNS")
	}}
	for _, tc := range []struct {
		name, preset                                              string
		cap, depth, pages, html, unique, links, redirects, failed int
		reason                                                    string
	}{
		{"one", "demo", 1, 3, 1, 1, 1, 10, 0, 0, "page_limit"},
		{"half", "demo", 100, 3, 100, 100, 100, 1000, 0, 0, "page_limit"},
		{"full", "demo", 200, 3, 200, 200, 200, 2000, 0, 0, "page_limit"},
		{"depth-zero", "demo", 100, 0, 4, 4, 4, 40, 0, 0, "frontier_empty"},
		{"depth-one", "demo", 200, 1, 32, 32, 32, 320, 0, 0, "frontier_empty"},
		{"exhausted", "demo", 10000, 20, 200, 200, 200, 2000, 0, 0, "frontier_empty"},
		{"edge-one", "edge", 1, 3, 1, 1, 1, 7, 0, 0, "page_limit"},
		{"edge-roots", "edge", 100, 0, 4, 4, 4, 28, 0, 0, "frontier_empty"},
		{"edge-cap", "edge", 20, 3, 20, 17, 16, 40, 2, 1, "page_limit"},
		{"edge-short", "edge", 100, 1, 20, 17, 16, 40, 2, 1, "frontier_empty"},
		{"edge-large", "edge", 200, 3, 20, 17, 16, 40, 2, 1, "frontier_empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config(tc.preset, tc.cap, tc.depth)
			if tc.cap == 1 {
				cfg.Roots = cfg.Roots[:1]
			}
			run, err := prepare(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if err := run.walk(t.Context()); err != nil {
				t.Fatal(err)
			}
			s := run.summary
			t.Logf("%s cap=%d depth=%d admitted=%d html=%d groups=%d links=%d redirects=%d failed=%d %s", tc.preset, tc.cap, tc.depth, s.Reserved, s.FetchedHTML, s.UniqueContent, s.Links, s.Redirects, s.Failed, s.StopReason)
			if s.Reserved != tc.pages || len(run.visits) != tc.pages || s.FetchedHTML != tc.html || s.UniqueContent != tc.unique || s.Links != tc.links || s.Redirects != tc.redirects || s.Failed != tc.failed || s.StopReason != tc.reason || s.Settled != s.Reserved || s.Indexed.Go != 0 || s.Indexed.OpenSearch != 0 {
				t.Fatal(s)
			}
			var m fixture.Manifest
			if err := json.Unmarshal(run.corpus.JSON(), &m); err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for i, v := range run.visits {
				task := run.queue[i]
				if seen[task.URL] || task.Depth > tc.depth || (i > 0 && task.Depth < run.queue[i-1].Depth) {
					t.Fatal("FIFO/limit error", i, task)
				}
				seen[task.URL] = true
				if i < len(cfg.Roots) && (task.URL != m.Roots[i] || task.Depth != 0 || task.Parent != "") {
					t.Fatal("seed order", task)
				}
				if task.Depth > 0 && !seen[task.Parent] {
					t.Fatal("parent not visited", task)
				}
				if i == len(cfg.Roots) && task.URL != m.Pages[len(cfg.Roots)].URL {
					t.Fatal("first child", task)
				}
				if v.Status == 200 && v.Page.Source.URL != task.URL {
					t.Fatal("wrong response", task)
				}
			}
			if tc.preset == "edge" && tc.pages == 20 {
				var got []int
				for _, q := range run.queue {
					got = append(got, slices.IndexFunc(m.Pages, func(p fixture.Page) bool { return p.URL == q.URL }))
				}
				if !slices.Equal(got, []int{0, 1, 2, 3, 4, 8, 12, 16, 5, 9, 13, 17, 6, 10, 14, 18, 7, 11, 15, 19}) {
					t.Fatal(got)
				}
			}
		})
	}
}

func TestFixtureBoundary(t *testing.T) {
	r, err := prepare(config("edge", 100, 3))
	if err != nil {
		t.Fatal(err)
	}
	seed := r.queue[0]
	for _, address := range []string{"https://example.invalid/", "http://fruit.khooj.test/unlisted", "http://127.0.0.1/"} {
		if _, err := r.fetch(t.Context(), address); err == nil {
			t.Fatal("accepted unlisted request")
		}
		if err := r.discover(seed, address, true); err == nil {
			t.Fatal("accepted out-of-manifest edge")
		}
	}
	if len(r.queue) != 4 {
		t.Fatal("unexpected discovery")
	}
	want := r.allowed[seed.URL]
	bad := want
	bad.SHA256 = "incorrect"
	r.allowed[seed.URL] = bad
	if _, err := r.fetch(t.Context(), seed.URL); err == nil {
		t.Fatal("accepted mismatched response")
	}
	r.allowed[seed.URL] = want
	if _, err := r.fetch(t.Context(), seed.URL); err != nil {
		t.Fatal("valid response did not recover", err)
	}
}

func TestRootOrderAndValidation(t *testing.T) {
	cfg := config("edge", 3, 0)
	cfg.Roots = []string{"java", "go", "java", "fruit"}
	r, err := prepare(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.walk(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r.summary.DuplicateSeeds != 1 || !slices.Equal(r.cfg.Roots, []string{"java", "go", "fruit"}) || r.summary.Reserved != 3 {
		t.Fatal(r.summary)
	}
	for i, name := range []string{"java", "go", "fruit"} {
		if r.queue[i].URL != "http://"+name+".khooj.test/" {
			t.Fatal(r.queue)
		}
	}
	for _, invalid := range []Config{config("live", 4, 1), config("edge", 0, 1), config("demo", -1, 1), config("edge", 3, 0), config("demo", 10001, 3), config("demo", 100, -1), config("edge", 100, 21)} {
		if _, err := prepare(invalid); err == nil {
			t.Fatal("accepted", invalid)
		}
	}
	for _, roots := range [][]string{nil, {""}, {"fruit", "https://example.org/"}, {"localhost"}, {"../go"}, {"fruit.khooj.test"}, {"127.0.0.1"}, {"//go"}} {
		cfg.Roots = roots
		if _, err := prepare(cfg); err == nil {
			t.Fatal("accepted", roots)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r, err = prepare(config("demo", 100, 3))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.walk(ctx); !errors.Is(err, context.Canceled) || len(r.visits) != 0 {
		t.Fatal("cancelled job admitted work")
	}
}
