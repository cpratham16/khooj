package urlkey

import (
	"crypto/sha256"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"HTTP://WWW.Example.TEST:80#top", "http://www.example.test/"},
		{"https://EXAMPLE.test:0443/A/b/", "https://example.test/A/b/"},
		{"https://example.test:80/A/b", "https://example.test:80/A/b"},
		{"http://example.test:443/a/B", "http://example.test:443/a/B"},
		{"https://[2001:db8::1]:443/", "https://[2001:db8::1]/"},
		{"https://Bücher.test:8443/日本", "https://xn--bcher-kva.test:8443/%E6%97%A5%E6%9C%AC"},
		{"https://x.test/a/../b//c/./d%2Fe", "https://x.test/b//c/d%2Fe"},
		{"https://x.test/%2e%2e/Foo%3Fbar", "https://x.test/%2e%2e/Foo%3Fbar"},
		{"https://x.test/?a=2&utm_medium=x&b=2&a=1&a=1&flag&x=&q=+/a%26b%3D%20#frag", "https://x.test/?a=2&b=2&a=1&a=1&flag&x=&q=+/a%26b%3D%20"},
		{"http://x.test/?utm_source=a&%75tm_term=2&utm_content&gclid=x&fbclid=2&utm_campaign=y", "http://x.test/"},
		{"http://x.test/?ref=1&utm_custom=2&UTM_SOURCE=3&&", "http://x.test/?ref=1&utm_custom=2&UTM_SOURCE=3&&"},
		{"http://x.test/?", "http://x.test/?"},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			k, err := Normalize(tc.raw)
			if err != nil || k.URL != tc.want || k.Hash != sha256.Sum256([]byte(tc.want)) {
				t.Fatalf("got %q, %v, want %q with SHA-256", k.URL, err, tc.want)
			}
			if again, err := Normalize(k.URL); err != nil || again != k {
				t.Fatal("normalization was not idempotent")
			}
		})
	}
}

func TestResolve(t *testing.T) {
	base, err := Normalize("https://x.test/a/b?keep=1")
	if err != nil {
		t.Fatal(err)
	}
	for ref, want := range map[string]string{
		"": "https://x.test/a/b?keep=1", "#again": "https://x.test/a/b?keep=1",
		"../next#top": "https://x.test/next", "?q=two": "https://x.test/a/b?q=two",
		"//OTHER.test:443/Hi": "https://other.test/Hi", "./b?keep=1&fbclid=y": "https://x.test/a/b?keep=1",
	} {
		k, err := base.Resolve(ref)
		if err != nil || k.URL != want {
			t.Errorf("%q => %q, %v, want %q", ref, k.URL, err, want)
		}
	}
	emptyQuery, err := Normalize("https://x.test/a?")
	if err != nil {
		t.Fatal(err)
	}
	if self, err := emptyQuery.Resolve("#section"); err != nil || self != emptyQuery {
		t.Errorf("self-link lost explicit empty query: %q", self.URL)
	}
	for _, raw := range []string{
		"", "folder", "//x.test/p", "/relative", "http:///empty", "https:opaque", "https://",
		"https://user:password@x.test/", "https://@x.test", "data:text/plain,no", "javascript:void(0)", "file:///path",
		"http://x.test:65536", "http://x.test:0", "http://x.test:", "http://x.test:-1",
		"http://[fe80::1%25eth0]", "http://[oops]", "http://x.test/a\\b", "http://x.test/a\nb",
		"http://x.test/%zz", "https://x.test/?q=%ff%", "http://bad..test", "http://x.test/?q=a b",
		"http://x.test/" + strings.Repeat("a", 8192), "http://x.test/" + strings.Repeat("世", 1000),
	} {
		if _, err := Normalize(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, ref := range []string{"//user@x.test/", "https:bad", "//", "///wrong.test/a", "javascript:alert(1)", "a\\b", "/\x00", "https:///nohost"} {
		if _, err := base.Resolve(ref); err == nil {
			t.Errorf("accepted reference %q", ref)
		}
	}
}
