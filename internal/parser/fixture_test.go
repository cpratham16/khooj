package parser_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cpratham16/khooj/internal/fixture"
	"github.com/cpratham16/khooj/internal/parser"
	"github.com/cpratham16/khooj/internal/urlkey"
)

// Exercise the actual fixture HTTP handler without resolving any virtual host.
func TestFixtureIdentity(t *testing.T) {
	for _, tc := range []struct {
		preset                                        string
		urls, html, groups, links, redirects, missing int
	}{
		{"demo", 200, 200, 200, 2000, 0, 0},
		{"edge", 20, 17, 16, 40, 2, 1},
	} {
		t.Run(tc.preset, func(t *testing.T) {
			c, err := fixture.Generate(tc.preset, 42)
			if err != nil {
				t.Fatal(err)
			}
			var m fixture.Manifest
			if err := json.Unmarshal(c.JSON(), &m); err != nil {
				t.Fatal(err)
			}
			sources := map[urlkey.Key]bool{}
			groups := map[string]parser.Page{}
			hashes := map[[32]byte]string{}
			var pages, links, redirects, missing int
			for i, want := range m.Pages {
				u, err := url.Parse(want.URL)
				if err != nil {
					t.Fatal(err)
				}
				raw := "HTTP://" + strings.ToUpper(u.Host) + ":80" + u.Path + "?utm_source=fixture#section"
				key, err := urlkey.Normalize(raw)
				if err != nil || key.URL != want.URL || key.Hash != sha256.Sum256([]byte(want.URL)) || sources[key] {
					t.Fatalf("%s: bad URL identity %+v %v", raw, key, err)
				}
				sources[key] = true
				r := httptest.NewRequest("GET", u.RequestURI(), nil)
				r.Host = u.Host
				w := httptest.NewRecorder()
				c.ServeHTTP(w, r)
				if w.Code != want.Status || w.Header().Get("Location") != want.Location || fmt.Sprintf("%x", sha256.Sum256(w.Body.Bytes())) != want.SHA256 {
					t.Fatalf("%s: unexpected response", want.URL)
				}
				switch w.Code {
				case 301, 302:
					dest, err := key.Resolve(w.Header().Get("Location"))
					if err != nil || dest.URL != want.Location {
						t.Fatalf("redirect %s", want.URL)
					}
					redirects++
					continue
				case 404:
					missing++
					continue
				case 200:
					pages++
				default:
					t.Fatalf("unexpected status %d", w.Code)
				}
				p, err := parser.Parse(raw, w.Body.Bytes())
				if err != nil || p.Source != key || p.Title != want.Title || p.Description != want.Description || p.Truncated || p.NoIndex || p.NoFollow {
					t.Fatalf("%s: incorrect metadata %+v, %v", want.URL, p, err)
				}
				text := fixtureText(want, i)
				if p.Text != text || p.TextHash != sha256.Sum256([]byte(text)) {
					t.Fatalf("%s: text %q, want %q", want.URL, p.Text, text)
				}
				if old, ok := groups[want.Group]; ok {
					if !old.SameContent(p) || old.Source == p.Source || len(old.Edges) != 1 || len(p.Edges) != 1 || old.Edges[0].Target == p.Edges[0].Target {
						t.Fatalf("%s: aliases lost their distinct edges", want.Group)
					}
				} else {
					groups[want.Group] = p
				}
				if group, ok := hashes[p.TextHash]; ok && group != want.Group {
					t.Fatalf("merged groups %s and %s", group, want.Group)
				}
				hashes[p.TextHash] = want.Group
				if len(p.Edges) != len(want.Links) {
					t.Fatalf("%s: wrong link count", want.URL)
				}
				for j, target := range want.Links {
					e := p.Edges[j]
					if e.Target.URL != target || e.Target.Hash != sha256.Sum256([]byte(target)) || e.Anchor != fmt.Sprintf("Related page %d", j+1) || !e.Follow || e.Occurrences != 1 {
						t.Fatalf("%s: edge %d = %+v, want %s", want.URL, j, e, target)
					}
					links++
				}
			}
			t.Logf("URLs=%d HTML=%d groups=%d aliases=%d links=%d redirects=%d missing=%d", len(sources), pages, len(hashes), pages-len(hashes), links, redirects, missing)
			if len(sources) != tc.urls || pages != tc.html || len(hashes) != tc.groups || len(groups) != tc.groups || links != tc.links || redirects != tc.redirects || missing != tc.missing {
				t.Fatal("unexpected fixture totals")
			}
		})
	}
}

// Derive the expected visible text from v1 metadata, independently of
// the parser. The edge preset omits two metadata fields and reuses entry 1.
func fixtureText(p fixture.Page, id int) string {
	heading := p.Title
	if heading == "" {
		heading = "Wildlife / Otter · 02"
	}
	_, question, _ := strings.Cut(p.Description, " — ")
	if question == "" {
		question = "How can a small program demonstrate the behavior?"
	}
	entry := id / 4
	if p.Group == "doc-004" {
		entry = 1
	}
	text := fmt.Sprintf("%s %s Sample 42, entry %d.", heading, question, entry)
	for i := range p.Links {
		text += fmt.Sprintf(" Related page %d", i+1)
	}
	return text
}
