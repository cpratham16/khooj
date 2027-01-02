// Package parser extracts identities and outgoing links from offline HTML.
// It performs no I/O and never makes a crawl authorization decision.
package parser

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/cpratham16/khooj/internal/urlkey"
	"golang.org/x/net/html"
)

const (
	MaxBytes       = 5 << 20
	MaxLinks       = 500
	maxAnchorBytes = 160
)

type Page struct {
	Source                       urlkey.Key
	Title, Description, Text     string
	TextHash                     [sha256.Size]byte
	Edges                        []Edge
	NoIndex, NoFollow, Truncated bool
}

type Edge struct {
	Target      urlkey.Key
	Anchor      string
	Occurrences int
	Follow      bool
}

// SameContent compares nonempty normalized text. Keep the metadata and
// edges of each source even if the documents are identical.
func (p Page) SameContent(other Page) bool {
	return p.Text != "" && p.TextHash == other.TextHash && p.Text == other.Text
}

// Parse expects the decompressed UTF-8 body of a successful HTML response.
func Parse(source string, body []byte) (Page, error) {
	if len(body) > MaxBytes {
		return Page{}, errors.New("HTML exceeds 5 MiB")
	}
	if !utf8.Valid(body) {
		return Page{}, errors.New("HTML must be UTF-8")
	}
	key, err := urlkey.Normalize(source)
	if err != nil {
		return Page{}, err
	}
	doc, err := html.Parse(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))))
	if err != nil {
		return Page{}, err
	}
	x := extractor{page: Page{Source: key}, base: key, seen: make(map[urlkey.Key]int)}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "head":
			x.readHead(n)
		case "body":
			x.walk(n)
			x.page.Text = clean(x.text.String())
			x.page.TextHash = sha256.Sum256([]byte(x.page.Text))
			return x.page, nil
		}
	}
	return Page{}, errors.New("HTML has no body")
}

type extractor struct {
	page  Page
	base  urlkey.Key
	text  strings.Builder
	links int
	seen  map[urlkey.Key]int
}

func attr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

func (x *extractor) readHead(head *html.Node) {
	var baseSeen bool
	for n := head.FirstChild; n != nil; n = n.NextSibling {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "title":
			if x.page.Title == "" && n.FirstChild != nil {
				x.page.Title = clean(n.FirstChild.Data)
			}
		case "base":
			// Only the first href can set the base. Fall back to the document
			// on invalid or cross-origin values, even if another base follows.
			if href, ok := attr(n, "href"); ok && !baseSeen {
				baseSeen = true
				if base, err := x.page.Source.Resolve(strings.TrimSpace(href)); err == nil && base.SameOrigin(x.page.Source) {
					x.base = base
				}
			}
		case "meta":
			name, _ := attr(n, "name")
			value, _ := attr(n, "content")
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "description":
				if x.page.Description == "" {
					x.page.Description = clean(value)
				}
			case "robots":
				for _, token := range strings.Fields(strings.ReplaceAll(strings.ToLower(value), ",", " ")) {
					switch token {
					case "noindex":
						x.page.NoIndex = true
					case "nofollow":
						x.page.NoFollow = true
					case "none":
						x.page.NoIndex, x.page.NoFollow = true, true
					}
				}
			}
		}
	}
}

// Insert whitespace at structural boundaries, but keep adjacent inline
// fragments intact. This is a static approximation, without CSS or JS.
func (x *extractor) walk(n *html.Node) {
	if n.Type == html.TextNode {
		x.text.WriteString(n.Data)
		return
	}
	if n.Type != html.ElementNode {
		return
	}
	if _, hidden := attr(n, "hidden"); hidden {
		return
	}
	switch n.Data {
	case "script", "style", "template", "noscript", "iframe", "head", "title":
		return
	case "address", "article", "aside", "blockquote", "br", "dd", "details", "div", "dl", "dt",
		"fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6",
		"header", "hr", "li", "main", "nav", "ol", "p", "pre", "section", "summary", "table",
		"td", "th", "tr", "ul":
		x.text.WriteByte(' ')
		defer x.text.WriteByte(' ')
	}
	start := x.text.Len()
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		x.walk(child)
	}
	if n.Data == "a" {
		if href, ok := attr(n, "href"); ok {
			x.link(n, href, x.text.String()[start:])
		}
	}
}

func (x *extractor) link(n *html.Node, href, label string) {
	if x.links >= MaxLinks {
		x.page.Truncated = true
		return
	}
	x.links++
	target, err := x.base.Resolve(strings.TrimSpace(href))
	if err != nil {
		return
	}
	rel, _ := attr(n, "rel")
	follow := !x.page.NoFollow
	for _, token := range strings.Fields(rel) {
		if strings.EqualFold(token, "nofollow") {
			follow = false
		}
	}
	if i, ok := x.seen[target]; ok {
		edge := &x.page.Edges[i]
		edge.Occurrences++
		edge.Follow = edge.Follow || follow
		return
	}
	x.seen[target] = len(x.page.Edges)
	sample := clean(label)
	if len(sample) > maxAnchorBytes {
		end := maxAnchorBytes
		for !utf8.RuneStart(sample[end]) {
			end--
		}
		sample = strings.Clone(sample[:end])
	}
	x.page.Edges = append(x.page.Edges, Edge{Target: target, Anchor: sample, Follow: follow, Occurrences: 1})
}
