package parser

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func parseTest(t *testing.T, markup string) Page {
	t.Helper()
	p, err := Parse("HTTPS://Example.test:443/docs/index?utm_source=1#here", []byte(markup))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParse(t *testing.T) {
	p := parseTest(t, `<!doctype html><head>
 <TITLE>A &amp; B</TITLE><meta content=" One   &quot;two&quot; " NAME="Description">
 <base href="../assets/"><base href="/ignore/"></head>
 <h1>Hello <em>wor</em>ld</h1><script>hidden</script><style>hidden</style>
 <div hidden><a href="/hide">hidden</a></div><!-- nope -->
 <template><a href="/hide">hidden</a></template><noscript>no</noscript>
 <p>Alpha&nbsp; &amp; beta<br>next</p><a href=" Item?q=1&amp;utm_source=x#f " rel="external NOFOLLOW"> Go <b>now</b> </a>
 <a href="Item?q=1">Again</a> <a href="//Else.test:443/" rel="nofollow">Stop</a>
 <a href="javascript:void(0)">Label</a> <a href="mailto:test@example.test">email</a>
 <a href="//user@example.test">denied</a>`)
	want := "Hello world Alpha & beta next Go now Again Stop Label email denied"
	if p.Source.URL != "https://example.test/docs/index" || p.Title != "A & B" || p.Description != "One \"two\"" || p.Text != want || p.TextHash != sha256.Sum256([]byte(want)) || p.NoIndex || p.NoFollow || p.Truncated {
		t.Fatalf("unexpected page %+v", p)
	}
	if len(p.Edges) != 2 {
		t.Fatal(p.Edges)
	}
	a, b := p.Edges[0], p.Edges[1]
	if a.Target.URL != "https://example.test/assets/Item?q=1" || a.Anchor != "Go now" || a.Occurrences != 2 || !a.Follow || b.Target.URL != "https://else.test/" || b.Follow {
		t.Fatal(p.Edges)
	}
}

func TestBaseAndLoops(t *testing.T) {
	for _, tc := range []struct{ base, want string }{
		{"../good/", "/good/x"}, {"https://EXAMPLE.TEST:443/good/", "/good/x"},
		{"http://example.test/other/", "/docs/x"}, {"//example.test:8443/other/", "/docs/x"},
		{"//else.test/", "/docs/x"}, {"https://u@example.test/", "/docs/x"},
		{"javascript:bad", "/docs/x"}, {"%zz", "/docs/x"},
	} {
		p := parseTest(t, `<base href="`+tc.base+`"><base href="/second/"><a href="x">x`)
		if len(p.Edges) != 1 || p.Edges[0].Target.URL != "https://example.test"+tc.want {
			t.Errorf("base %q: %+v", tc.base, p.Edges)
		}
	}
	p := parseTest(t, `<meta name=robots content="INDEX, noFOLLOW"><meta name=ROBOTS content="noindex"><a href="#top">one</a><a href="">two</a><a href="./index#b">three</a><a>no link</a>`)
	if !p.NoIndex || !p.NoFollow || len(p.Edges) != 1 || p.Edges[0].Target != p.Source || p.Edges[0].Follow || p.Edges[0].Occurrences != 3 {
		t.Fatal(p)
	}
}

func TestSameContent(t *testing.T) {
	a := parseTest(t, `<title>one</title>Hi <a href="/a">there</a>`)
	b, err := Parse("https://example.test/alias", []byte("<title>two</title><div>Hi\n<a href='/b'>there</a></div>"))
	if err != nil || !a.SameContent(b) || a.Source == b.Source || a.Edges[0].Target == b.Edges[0].Target {
		t.Fatalf("%v, %v, %v", a, b, err)
	}
	b.Text = "different"
	if a.SameContent(b) {
		t.Fatal("hash equality alone must not merge documents")
	}
	empty := parseTest(t, "<title>Only metadata</title><script>x</script>")
	if empty.Text != "" || empty.SameContent(empty) {
		t.Fatal("empty text grouped")
	}
}

func TestLimits(t *testing.T) {
	if p := parseTest(t, "<p>ok</p>"+strings.Repeat(" ", MaxBytes-len("<p>ok</p>"))); p.Text != "ok" {
		t.Fatal("rejected 5 MiB body")
	}
	label := strings.Repeat("界", 80)
	policy := parseTest(t, "\ufeff<meta name=robots content=none><a href='/'>"+label+"</a>")
	if !policy.NoIndex || !policy.NoFollow || len(policy.Edges) != 1 || policy.Edges[0].Follow || policy.Edges[0].Anchor != strings.Repeat("界", 53) || policy.Text != label {
		t.Fatal("expected full text, robots flags and a UTF-8 sample within 160 bytes")
	}
	for _, input := range [][]byte{{0xff}, bytes.Repeat([]byte("x"), MaxBytes+1)} {
		if _, err := Parse("https://example.test", input); err == nil {
			t.Error("invalid input accepted")
		}
	}
	if _, err := Parse("javascript:bad", nil); err == nil {
		t.Error("unsafe source accepted")
	}
	var body strings.Builder
	for i := range MaxLinks {
		fmt.Fprintf(&body, "<a href='/%d'>x</a>", i)
	}
	if p := parseTest(t, body.String()); len(p.Edges) != 500 || p.Truncated {
		t.Fatal("incorrect at limit")
	}
	p := parseTest(t, body.String()+"<a href='/more'>last</a><p>after</p>")
	if len(p.Edges) != 500 || !p.Truncated || !strings.HasSuffix(p.Text, "last after") {
		t.Fatal("incorrect truncation")
	}
}
