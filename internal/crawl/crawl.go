// Package crawl runs a bounded FIFO traversal of a generated fixture.
// The only page source is a local Corpus. No URL is ever used as a dial target.
package crawl

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"github.com/cpratham16/khooj/internal/fixture"
	"github.com/cpratham16/khooj/internal/parser"
	"github.com/cpratham16/khooj/internal/urlkey"
)

type Config struct {
	Preset   string   `json:"preset"`
	Seed     uint64   `json:"seed"`
	Roots    []string `json:"roots"`
	MaxPages int      `json:"maxPages"`
	MaxDepth int      `json:"maxDepth"`
}

type Summary struct {
	JobID string `json:"jobId"`
	Config
	Manifest       string `json:"manifestSha256"`
	DuplicateSeeds int    `json:"duplicateSeeds"`
	Discovered     int    `json:"discovered"`
	Reserved       int    `json:"reserved"`
	Settled        int    `json:"settled"`
	FetchedHTML    int    `json:"fetchedHtml"`
	UniqueContent  int    `json:"uniqueContent"`
	Links          int    `json:"links"`
	Redirects      int    `json:"redirects"`
	Failed         int    `json:"failed"`
	Indexed        struct {
		Go         int `json:"go"`
		OpenSearch int `json:"opensearch"`
	} `json:"indexed"`
	StopReason string `json:"stopReason"`
}

type task struct {
	URL, Parent string
	Depth       int
}

type visit struct {
	ReservedAt time.Time
	Status     int
	Body       []byte
	Page       parser.Page
	Location   string
}

type traversal struct {
	orderedPages []fixture.Page
	cfg          Config
	corpus       *fixture.Corpus
	allowed      map[string]fixture.Page
	seen         map[string]bool
	queue        []task
	visits       []visit // FIFO means visits[i] always belongs to queue[i].
	summary      Summary
}

// Validate rejects unsupported input before the CLI accesses secrets or storage.
func Validate(cfg Config) error {
	_, err := prepare(cfg)
	return err
}

func prepare(cfg Config) (*traversal, error) {
	if cfg.MaxPages < 1 || cfg.MaxPages > 10000 || cfg.MaxDepth < 0 || cfg.MaxDepth > 20 {
		return nil, errors.New("expected max-pages 1..10000 and max-depth 0..20")
	}
	if len(cfg.Roots) == 0 {
		return nil, errors.New("choose at least one fixture root")
	}
	corpus, err := fixture.Generate(cfg.Preset, cfg.Seed)
	if err != nil {
		return nil, err
	}
	var m fixture.Manifest
	if err := json.Unmarshal(corpus.JSON(), &m); err != nil {
		return nil, err
	}
	roots := map[string]string{}
	for _, address := range m.Roots {
		u, err := url.Parse(address)
		if err != nil {
			return nil, err
		}
		roots[strings.TrimSuffix(u.Hostname(), ".khooj.test")] = address
	}
	r := &traversal{corpus: corpus, allowed: make(map[string]fixture.Page), seen: make(map[string]bool)}
	r.orderedPages = m.Pages
	for _, p := range m.Pages {
		r.allowed[p.URL] = p
	}
	var distinct []string
	for i, name := range cfg.Roots {
		address, ok := roots[name]
		if !ok {
			return nil, fmt.Errorf("invalid fixture root at position %d", i+1)
		}
		if r.seen[address] {
			r.summary.DuplicateSeeds++
			continue
		}
		distinct = append(distinct, name)
		r.seen[address] = true
		r.queue = append(r.queue, task{URL: address})
	}
	if len(distinct) > cfg.MaxPages {
		return nil, errors.New("max-pages must cover all distinct roots")
	}
	cfg.Roots = distinct
	r.cfg = cfg
	r.summary.Config = cfg
	r.summary.Manifest = corpus.Digest()
	return r, nil
}

func (r *traversal) fetch(ctx context.Context, address string) (visit, error) {
	expected, ok := r.allowed[address]
	if !ok {
		return visit{}, errors.New("URL outside fixture manifest")
	}
	u, err := url.Parse(address)
	if err != nil {
		return visit{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.RequestURI(), nil)
	if err != nil {
		return visit{}, err
	}
	req.Host = u.Host
	w := httptest.NewRecorder()
	r.corpus.ServeHTTP(w, req)
	v := visit{Status: w.Code, Body: w.Body.Bytes(), Location: w.Header().Get("Location")}
	if w.Code != expected.Status || v.Location != expected.Location || len(v.Body) != expected.Bytes || fmt.Sprintf("%x", sha256.Sum256(v.Body)) != expected.SHA256 {
		return visit{}, errors.New("fixture response differs from manifest")
	}
	switch v.Status {
	case 200:
		if w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			return visit{}, errors.New("expected fixture HTML")
		}
		v.Page, err = parser.Parse(address, v.Body)
		if err != nil {
			return visit{}, err
		}
		if v.Page.Truncated {
			return visit{}, errors.New("fixture exceeds link bound")
		}
	case 301, 302:
		source, err := urlkey.Normalize(address)
		if err != nil {
			return visit{}, err
		}
		target, err := source.Resolve(v.Location)
		if err != nil {
			return visit{}, err
		}
		v.Location = target.URL
	case 404:
	default:
		return visit{}, errors.New("unexpected fixture status")
	}
	return v, nil
}

func (r *traversal) discover(parent task, target string, follow bool) error {
	if _, ok := r.allowed[target]; !ok {
		return errors.New("target outside fixture manifest")
	}
	if !follow || parent.Depth >= r.cfg.MaxDepth || r.seen[target] {
		return nil
	}
	r.seen[target] = true
	r.queue = append(r.queue, task{URL: target, Parent: parent.URL, Depth: parent.Depth + 1})
	return nil
}

func (r *traversal) walk(ctx context.Context) error {
	texts := map[[sha256.Size]byte]string{}
	s := &r.summary
	for s.Reserved < len(r.queue) && s.Reserved < r.cfg.MaxPages {
		if err := ctx.Err(); err != nil {
			return err
		}
		current := r.queue[s.Reserved]
		s.Reserved++
		reservedAt := time.Now()
		v, err := r.fetch(ctx, current.URL)
		v.ReservedAt = reservedAt
		if err != nil {
			return err
		}
		switch v.Status {
		case 200:
			s.FetchedHTML++
			p := v.Page
			if p.Text != "" {
				if prior, ok := texts[p.TextHash]; ok && prior != p.Text {
					return errors.New("text digest collision")
				}
				texts[p.TextHash] = p.Text
			}
			// Aliases share text but each contributes its own edges.
			for _, edge := range p.Edges {
				if err := r.discover(current, edge.Target.URL, edge.Follow); err != nil {
					return err
				}
				s.Links++
			}
		case 301, 302:
			s.Redirects++
			if err := r.discover(current, v.Location, true); err != nil {
				return err
			}
		case 404:
			s.Failed++
		}
		r.visits = append(r.visits, v)
		s.Settled++
	}
	s.Discovered = len(r.queue)
	s.UniqueContent = len(texts)
	s.StopReason = "frontier_empty"
	if s.Reserved == r.cfg.MaxPages {
		s.StopReason = "page_limit"
	}
	return ctx.Err()
}
