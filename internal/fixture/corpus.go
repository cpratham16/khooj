// Package fixture generates deterministic synthetic websites. It never fetches live URLs.
package fixture

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math/rand/v2"
	"slices"
	"strings"
)

const Version = "v1"

type Manifest struct {
	Version string   `json:"version"`
	Preset  string   `json:"preset"`
	Seed    uint64   `json:"seed"`
	Roots   []string `json:"roots"`
	Pages   []Page   `json:"pages"`
}

// Links are HTML anchors. Location is a separate HTTP redirect edge.
// Only successful HTML documents belong to content groups.
type Page struct {
	URL         string   `json:"url"`
	Status      int      `json:"status"`
	Group       string   `json:"contentGroup,omitempty"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Links       []string `json:"links"`
	Location    string   `json:"location,omitempty"`
	Bytes       int      `json:"bytes"`
	SHA256      string   `json:"sha256"`
}

type Corpus struct {
	manifest Manifest
	bodies   map[string][]byte
	index    map[string]int
}

var topics = [...]struct {
	host, name string
	subjects   [5]string
	questions  [5]string
}{
	{"fruit.khooj.test", "Fruit",
		[5]string{"Mango", "Papaya", "Apple", "Guava", "Pear"},
		[5]string{"How does the aroma change as the fruit ripens?", "Which varieties have the firmest flesh?", "How does harvest season affect flavor?", "What colors appear under the skin?", "How does the texture change during storage?"}},
	{"wildlife.khooj.test", "Wildlife",
		[5]string{"Tiger", "Elephant", "Otter", "Leopard", "Deer"},
		[5]string{"How can tracks reveal movement through a forest?", "Where are the nearest water sources?", "How does the habitat change with the seasons?", "What do camera traps record after sunset?", "Which paths connect feeding areas?"}},
	{"go.khooj.test", "Go",
		[5]string{"Goroutines", "Channels", "Interfaces", "Slices", "Maps"},
		[5]string{"How can a small program demonstrate the behavior?", "What does a table-driven test cover?", "Which operations allocate memory?", "How does concurrent access affect the result?", "What should a benchmark measure?"}},
	{"java.khooj.test", "Java",
		[5]string{"Collections", "Streams", "Iterators", "Generics", "Records"},
		[5]string{"Which examples illustrate type safety?", "How does a unit test handle empty input?", "What changes when the data grows?", "Which operations create new objects?", "How does the example behave across threads?"}},
}

// IDs are interleaved by host. IDs 0..3 are the four roots.
func address(id int) string {
	root := "http://" + topics[id%len(topics)].host + "/"
	if id < len(topics) {
		return root
	}
	return fmt.Sprintf("%sp/%d", root, id/len(topics))
}

func Generate(preset string, seed uint64) (*Corpus, error) {
	var size int
	switch preset {
	case "demo":
		size = 200
	case "edge":
		size = 20
	default:
		return nil, errors.New("preset must be demo or edge")
	}
	c := &Corpus{
		manifest: Manifest{Version: Version, Preset: preset, Seed: seed},
		bodies:   make(map[string][]byte, size), index: make(map[string]int, size),
	}
	for i := range topics {
		c.manifest.Roots = append(c.manifest.Roots, address(i))
	}
	rng := rand.New(rand.NewPCG(seed, 1))
	for id := range size {
		p := Page{URL: address(id), Status: 200, Links: []string{}}
		if preset == "demo" {
			for _, target := range demoLinks(id, size, rng) {
				p.Links = append(p.Links, address(target))
			}
		} else {
			edgeCase(&p, id)
		}
		var body []byte
		switch p.Status {
		case 200:
			group := id
			if preset == "edge" && id == 8 {
				group = 4
			}
			topic := topics[group%len(topics)]
			entry := group / len(topics)
			subject := topic.subjects[entry%len(topic.subjects)]
			question := topic.questions[entry/len(topic.subjects)%len(topic.questions)]
			p.Group = fmt.Sprintf("doc-%03d", group)
			heading := fmt.Sprintf("%s / %s · %02d", topic.name, subject, entry)
			p.Title = heading
			p.Description = subject + " — " + question
			if preset == "edge" {
				if id == 9 {
					p.Title = ""
				}
				if id == 10 {
					p.Description = ""
				}
			}
			text := fmt.Sprintf("%s Sample %d, entry %d.", question, seed, entry)
			body = render(p, heading, text)
			if preset == "demo" {
				if len(body) > 8192 {
					return nil, errors.New("demo page exceeds 8 KiB")
				}
				// Keep response sizes fixed without adding tokens to the visible text.
				body = append(body, strings.Repeat(" ", 8192-len(body))...)
			}
		case 404:
			body = []byte("Fixture page missing\n")
		}
		p.Bytes = len(body)
		p.SHA256 = fmt.Sprintf("%x", sha256.Sum256(body))
		c.bodies[p.URL] = body
		c.index[p.URL] = id
		c.manifest.Pages = append(c.manifest.Pages, p)
	}
	return c, nil
}

// Reserve seven tree edges per parent. From the four seeds all 200 pages
// are at depth two or less. Fill unused slots without repeats or self-links.
func demoLinks(id, size int, rng *rand.Rand) []int {
	var links []int
	for i := range topics {
		if i != id%4 {
			links = append(links, i)
		}
	}
	for child := 4 + 7*id; child < 4+7*(id+1) && child < size; child++ {
		links = append(links, child)
	}
	for len(links) < 10 {
		candidate := rng.IntN(size)
		if candidate != id && !slices.Contains(links, candidate) {
			links = append(links, candidate)
		}
	}
	return links
}

func edgeCase(p *Page, id int) {
	if id < 4 {
		for i := range topics {
			if i != id {
				p.Links = append(p.Links, address(i))
			}
		}
		for child := id + 4; child < 20; child += 4 {
			p.Links = append(p.Links, address(child))
		}
		return
	}
	switch id {
	case 15: // Dangling document.
	case 16:
		p.Status, p.Location = 301, address(4)
	case 17:
		p.Status, p.Location = 302, address(16)
	case 19:
		p.Status = 404
	default:
		// 4 and 8 share text but keep distinct outgoing links. 3, 5 and 6
		// link to the broken target. Include a self-link and a two-page cycle.
		targets := map[int]int{4: 5, 5: 19, 6: 19, 7: 7, 8: 9, 9: 0, 10: 1, 11: 2, 12: 13, 13: 12, 14: 15, 18: 3}
		p.Links = append(p.Links, address(targets[id]))
	}
}

func render(p Page, heading, text string) []byte {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"en\"><head>")
	if p.Title != "" {
		fmt.Fprintf(&b, "<title>%s</title>", html.EscapeString(p.Title))
	}
	if p.Description != "" {
		fmt.Fprintf(&b, `<meta name="description" content="%s"/>`, html.EscapeString(p.Description))
	}
	fmt.Fprintf(&b, "</head><body><h1>%s</h1><p>%s</p>", html.EscapeString(heading), html.EscapeString(text))
	for i, target := range p.Links {
		fmt.Fprintf(&b, `<a href="%s">Related page %d</a> `, html.EscapeString(target), i+1)
	}
	b.WriteString("</body></html>")
	return []byte(b.String())
}

// JSON is the canonical digest input, without a trailing newline.
func (c *Corpus) JSON() []byte {
	data, err := json.Marshal(c.manifest)
	if err != nil {
		panic(err)
	} // Manifest contains only primitive fields and slices.
	return data
}

func (c *Corpus) Digest() string { return fmt.Sprintf("%x", sha256.Sum256(c.JSON())) }
