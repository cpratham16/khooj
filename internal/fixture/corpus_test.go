package fixture

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"net/url"
	"slices"
	"testing"
)

func TestPresets(t *testing.T) {
	for _, tc := range []struct {
		preset                          string
		total, ok, groups, links, depth int
		digest                          string
	}{
		{"demo", 200, 200, 200, 2000, 2, "03247a044a6edde6b77a1913d152a3789ba757c1771f6b22f25ed64efb06c196"},
		{"edge", 20, 17, 16, 40, 1, "8166b701d712339d5b770d4920efa4ebf0621f876431e6a731c34e1931236d38"},
	} {
		t.Run(tc.preset, func(t *testing.T) {
			c, err := Generate(tc.preset, 42)
			if err != nil {
				t.Fatal(err)
			}
			repeat, err := Generate(tc.preset, 42)
			if err != nil || repeat.Digest() != c.Digest() {
				t.Fatal("not reproducible")
			}
			other, err := Generate(tc.preset, 43)
			if err != nil || c.Digest() == other.Digest() {
				t.Fatal("seed ignored")
			}
			raw := c.JSON()
			sum := sha256.Sum256(raw)
			if c.Digest() != hex.EncodeToString(sum[:]) {
				t.Fatal("digest must cover the exact emitted bytes")
			}
			if c.Digest() != tc.digest {
				t.Fatalf("v1 seed 42 manifest changed: %s", c.Digest())
			}
			var m Manifest
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			if m.Version != "v1" || m.Preset != tc.preset || m.Seed != 42 || len(m.Pages) != tc.total {
				t.Fatal("invalid manifest")
			}
			roots := []string{"http://fruit.khooj.test/", "http://wildlife.khooj.test/", "http://go.khooj.test/", "http://java.khooj.test/"}
			if !slices.Equal(m.Roots, roots) {
				t.Fatal(m.Roots)
			}
			pages := map[string]Page{}
			groups := map[string]string{}
			texts := map[string]string{}
			incoming := map[string]int{}
			codes := map[int]int{}
			links, dangling, loops, missingTitle, missingDesc := 0, 0, 0, 0, 0
			for _, p := range m.Pages {
				u, err := url.Parse(p.URL)
				if err != nil || u.Scheme != "http" || !slices.Contains(roots, "http://"+u.Host+"/") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
					t.Fatalf("invalid URL %q", p.URL)
				}
				if _, ok := pages[p.URL]; ok {
					t.Fatalf("duplicate %s", p.URL)
				}
				pages[p.URL] = p
				codes[p.Status]++
				for i, target := range p.Links {
					if slices.Contains(p.Links[:i], target) {
						t.Fatalf("repeated target %s", target)
					}
					if target == p.URL {
						loops++
					}
					incoming[target]++
					links++
				}
				if p.Status != 200 {
					if p.Group != "" || len(p.Links) != 0 || (p.Status == 404) != (p.Location == "") {
						t.Fatalf("bad error or redirect %+v", p)
					}
					continue
				}
				if p.Location != "" || p.Group == "" {
					t.Fatal(p.URL)
				}
				if len(p.Links) == 0 {
					dangling++
				}
				if tc.preset == "demo" && (len(p.Links) != 10 || p.Bytes != 8192) {
					t.Fatalf("wrong size or fan-out %s", p.URL)
				}
				// Inspect actual markup independently of the generator's graph and group IDs.
				var html struct {
					Title string `xml:"head>title"`
					Meta  struct {
						Content string `xml:"content,attr"`
					} `xml:"head>meta"`
					Body struct {
						Heading   string `xml:"h1"`
						Paragraph string `xml:"p"`
						Anchors   []struct {
							Href string `xml:"href,attr"`
							Text string `xml:",chardata"`
						} `xml:"a"`
					} `xml:"body"`
				}
				if err := xml.Unmarshal(c.bodies[p.URL], &html); err != nil {
					t.Fatal(err)
				}
				if html.Title == "" {
					missingTitle++
				}
				if html.Meta.Content == "" {
					missingDesc++
				}
				if html.Title != p.Title || html.Meta.Content != p.Description || html.Body.Heading == "" || html.Body.Paragraph == "" {
					t.Fatalf("missing content %s", p.URL)
				}
				visible := html.Body.Heading + " " + html.Body.Paragraph
				var actual []string
				for _, a := range html.Body.Anchors {
					actual = append(actual, a.Href)
					visible += " " + a.Text
				}
				if !slices.Equal(actual, p.Links) {
					t.Fatalf("links differ at %s", p.URL)
				}
				if prior, ok := groups[p.Group]; ok && prior != visible {
					t.Fatal("false duplicate")
				}
				if prior, ok := texts[visible]; ok && prior != p.Group {
					t.Fatal("missed duplicate")
				}
				groups[p.Group] = visible
				texts[visible] = p.Group
			}
			if codes[200] != tc.ok || len(groups) != tc.groups || links != tc.links {
				t.Fatal(codes, len(groups), links)
			}
			if tc.preset == "edge" {
				if codes[301] != 1 || codes[302] != 1 || codes[404] != 1 || dangling != 1 || loops != 1 || missingTitle != 1 || missingDesc != 1 {
					t.Fatal("wrong edge classes", codes, dangling, loops, missingTitle, missingDesc)
				}
				for _, p := range pages {
					if p.Status == 404 && incoming[p.URL] != 3 {
						t.Fatal("broken target must have three incoming edges")
					}
					if p.Location != "" && pages[p.Location].Status == 0 {
						t.Fatal("off-manifest redirect")
					}
				}
				if m.Pages[4].Group != m.Pages[8].Group || slices.Equal(m.Pages[4].Links, m.Pages[8].Links) {
					t.Fatal("aliases must retain distinct edges")
				}
			} else if loops+missingTitle+missingDesc+dangling != 0 {
				t.Fatal("unclean demo")
			}
			for _, root := range roots {
				for _, otherRoot := range roots {
					if root != otherRoot && !slices.Contains(pages[root].Links, otherRoot) {
						t.Fatal("disconnected topic roots")
					}
				}
			}
			// Check shortest-path coverage without assuming any particular URL ordering.
			wave := roots
			seen := map[string]bool{}
			for depth := 0; len(wave) > 0; depth++ {
				var next []string
				for _, address := range wave {
					if seen[address] {
						continue
					}
					page, ok := pages[address]
					if !ok || depth > tc.depth {
						t.Fatalf("unreachable target %s at depth %d", address, depth)
					}
					seen[address] = true
					next = append(next, page.Links...)
				}
				wave = next
			}
			if len(seen) != tc.total {
				t.Fatal("graph incomplete", len(seen))
			}
			t.Logf("pages=%d groups=%d links=%d statuses=%v sha256=%s", len(seen), len(groups), links, codes, c.Digest())
		})
	}
}

func TestUnknownPreset(t *testing.T) {
	for _, s := range []string{"", "custom", "https://example.invalid/", "../demo", "DEMO"} {
		if _, err := Generate(s, 42); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
