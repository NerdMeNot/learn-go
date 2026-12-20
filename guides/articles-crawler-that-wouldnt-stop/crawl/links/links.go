// Package links finds the links in a page. A regular expression is enough for the fake
// web's simple HTML; a real crawler would use an HTML parser (golang.org/x/net/html).
package links

import (
	"net/url"
	"regexp"
)

var href = regexp.MustCompile(`href="([^"]+)"`)

// In returns the absolute URLs of every link in body, resolved against the page's URL.
func In(page string, body []byte) []string {
	base, err := url.Parse(page)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range href.FindAllSubmatch(body, -1) {
		if u, err := base.Parse(string(m[1])); err == nil {
			out = append(out, u.String())
		}
	}
	return out
}

// SameHost reports whether two URLs are on the same host.
func SameHost(a, b string) bool {
	ua, err1 := url.Parse(a)
	ub, err2 := url.Parse(b)
	return err1 == nil && err2 == nil && ua.Host == ub.Host
}

// Host is the host part of a URL ("127.0.0.1:41234").
func Host(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}
