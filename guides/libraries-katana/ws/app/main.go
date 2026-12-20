package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"

	"github.com/projectdiscovery/katana/pkg/engine/standard"
	"github.com/projectdiscovery/katana/pkg/output"
	"github.com/projectdiscovery/katana/pkg/types"
)

func main() {
	// A second site, on a different hostname ("localhost" instead of 127.0.0.1).
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<h1>Somebody else's site</h1>`)
	}))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<a href="/about">About</a>
<a href="/products/">Products</a>
<a href="%s/">Our partner</a>
<script src="/static/app.js"></script>
<form action="/search" method="get"><input name="q"></form>`, otherURL)
	})
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="/">Home</a> <a href="/team/ada">Ada</a>`)
	})
	mux.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a href="/products/widget">Widget</a>`)
	})
	mux.HandleFunc("/products/widget", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<img src="/img/widget.png">`)
	})
	mux.HandleFunc("/static/app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		fmt.Fprint(w, `console.log("hi")`)
	})
	site := httptest.NewServer(mux)
	defer site.Close()

	var mu sync.Mutex
	var lines []string
	options := &types.Options{
		MaxDepth:     3,
		FieldScope:   "rdn",
		BodyReadSize: 2 << 20,
		Timeout:      10,
		Concurrency:  5,
		Parallelism:  5,
		Strategy:     "breadth-first",
		Silent:       true,
		OnResult: func(r output.Result) {
			status := 0
			if r.Response != nil {
				status = r.Response.StatusCode
			}
			path := strings.TrimPrefix(r.Request.URL, site.URL)
			if path == "" {
				path = "/"
			}
			mu.Lock()
			lines = append(lines, fmt.Sprintf("%-3d %-6s %-7s %s", status, r.Request.Tag, r.Request.Attribute, path))
			mu.Unlock()
		},
	}
	crawlerOptions, err := types.NewCrawlerOptions(options)
	if err != nil {
		panic(err)
	}
	defer crawlerOptions.Close()
	crawler, err := standard.New(crawlerOptions)
	if err != nil {
		panic(err)
	}
	defer crawler.Close()

	if err := crawler.Crawl(site.URL); err != nil {
		panic(err)
	}

	sort.Strings(lines)
	fmt.Println("--- what OnResult saw")
	for _, l := range lines {
		fmt.Println(l)
	}
}
