package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"

	"github.com/gocolly/colly/v2"
)

func main() {
	// Stand-in: one local server answers for every host name, so that
	// example.com and www.example.com both work without a network.
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprint(w, `<a href="http://www.example.com/blog">Blog</a> <a href="/about">About</a>`)
			return
		}
		fmt.Fprint(w, "<p>hello</p>")
	}))
	defer site.Close()
	dialSite := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, site.Listener.Addr().String())
	}

	crawl := func(allowed ...string) {
		fmt.Printf("AllowedDomains: %q\n", allowed)
		c := colly.NewCollector(colly.AllowedDomains(allowed...))
		c.WithTransport(&http.Transport{DialContext: dialSite})
		c.OnRequest(func(r *colly.Request) {
			fmt.Println("  GET", r.URL)
		})
		c.OnHTML("a[href]", func(e *colly.HTMLElement) {
			link := e.Attr("href")
			fmt.Printf("    link %-30s %v\n", link, e.Request.Visit(link))
		})
		c.Visit("http://example.com/")
	}

	crawl("example.com")
	crawl("example.com", "www.example.com")
}
