// Package urlkey computes URL identity without DNS or network access.
// A valid key does not authorize a fetch.
package urlkey

import (
	"crypto/sha256"
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// Bound the cost of resolving many references against one long base.
const maxURLBytes = 8192

var errInvalid = errors.New("invalid HTTP(S) URL")

// Key is comparable. Use the whole key for equality, not just the digest.
type Key struct {
	URL  string
	Hash [sha256.Size]byte
}

func Normalize(raw string) (Key, error) {
	return resolve(nil, raw)
}

// Resolve accepts relative links, including empty and fragment-only self-links.
func (k Key) Resolve(ref string) (Key, error) {
	base, err := url.Parse(k.URL)
	if err != nil || base.Host == "" {
		return Key{}, errInvalid
	}
	return resolve(base, ref)
}

func (k Key) SameOrigin(other Key) bool {
	a, errA := url.Parse(k.URL)
	b, errB := url.Parse(other.URL)
	return errA == nil && errB == nil && a.Host != "" && a.Scheme == b.Scheme && a.Host == b.Host
}

func resolve(base *url.URL, raw string) (Key, error) {
	if len(raw) > maxURLBytes || !utf8.ValidString(raw) || strings.Contains(raw, "\\") {
		return Key{}, errInvalid
	}
	ref, err := url.Parse(raw)
	// Do not let an empty authority inherit the base host. Never return
	// net/url errors that could include untrusted credentials or query data.
	if err != nil || ref.User != nil || ref.Opaque != "" || (strings.HasPrefix(raw, "//") && ref.Host == "") {
		return Key{}, errInvalid
	}
	if base == nil {
		if !ref.IsAbs() {
			return Key{}, errInvalid
		}
		base = &url.URL{}
	}
	u := base.ResolveReference(ref)
	// ResolveReference inherits RawQuery for a self-link but omits the
	// separate ForceQuery bit that distinguishes "/a?" from "/a".
	if base.ForceQuery && (raw == "" || strings.HasPrefix(raw, "#")) {
		u.ForceQuery = true
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") {
		return Key{}, errInvalid
	}
	host := u.Hostname()
	if strings.HasPrefix(u.Host, "[") {
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.Is6() || ip.Zone() != "" {
			return Key{}, errInvalid
		}
		host = "[" + ip.String() + "]"
	} else {
		host, err = idna.Lookup.ToASCII(host)
		if err != nil || host == "" || strings.HasPrefix(host, ".") || strings.Contains(host, "..") {
			return Key{}, errInvalid
		}
		host = strings.ToLower(host)
	}
	if p := u.Port(); p != "" {
		port, err := strconv.ParseUint(p, 10, 16)
		if err != nil || port == 0 {
			return Key{}, errInvalid
		}
		if !(port == 80 && u.Scheme == "http" || port == 443 && u.Scheme == "https") {
			host += ":" + strconv.Itoa(int(port))
		}
	}
	u.Host = host
	if u.Path == "" {
		u.Path = "/"
	}
	u.Fragment, u.RawFragment = "", ""
	if u.RawQuery != "" {
		if _, err := url.QueryUnescape(u.RawQuery); err != nil || strings.Contains(u.RawQuery, " ") {
			return Key{}, errInvalid
		}
		kept := []string{}
		for part := range strings.SplitSeq(u.RawQuery, "&") {
			name, _, _ := strings.Cut(part, "=")
			name, _ = url.QueryUnescape(name)
			// Preserve the original spelling, order and multiplicity of all other fields.
			switch name {
			case "utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content", "gclid", "fbclid":
				continue
			}
			kept = append(kept, part)
		}
		u.RawQuery = strings.Join(kept, "&")
		u.ForceQuery = len(kept) > 0 && u.RawQuery == ""
	}
	canonical := u.String()
	if len(canonical) > maxURLBytes {
		return Key{}, errInvalid
	}
	return Key{URL: canonical, Hash: sha256.Sum256([]byte(canonical))}, nil
}
