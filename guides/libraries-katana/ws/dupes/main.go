package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	"github.com/projectdiscovery/gologger"
	"github.com/projectdiscovery/gologger/levels"
	"github.com/projectdiscovery/katana/pkg/engine/standard"
	"github.com/projectdiscovery/katana/pkg/output"
	"github.com/projectdiscovery/katana/pkg/types"
)

// quiet throws away everything katana would print by itself.
type quiet struct{}

func (quiet) Write([]byte, levels.Level) {}

func main() {
	gologger.DefaultLogger.SetWriter(quiet{})

	// A front page that links to five product pages. Every product page
	// is the same empty shell, the kind a script would fill in later.
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/product/") {
			fmt.Fprint(w, `<div id="app">Loading...</div>`)
			return
		}
		for i := range 5 {
			fmt.Fprintf(w, `<a href="/product/%d">Product %d</a> `, i, i)
		}
	}))
	defer site.Close()

	for _, disable := range []bool{false, true} {
		var pages atomic.Int32
		options := &types.Options{
			MaxDepth:            3,
			FieldScope:          "rdn",
			BodyReadSize:        2 << 20,
			Timeout:             10,
			Concurrency:         1, // one worker, so the count below is steady
			Parallelism:         1,
			Strategy:            "breadth-first",
			DisableUniqueFilter: disable,
			OnResult: func(r output.Result) {
				if r.Response != nil {
					pages.Add(1)
				}
			},
		}
		crawlerOptions, err := types.NewCrawlerOptions(options)
		if err != nil {
			panic(err)
		}
		crawler, err := standard.New(crawlerOptions)
		if err != nil {
			panic(err)
		}
		if err := crawler.Crawl(site.URL); err != nil {
			panic(err)
		}
		crawler.Close()
		crawlerOptions.Close()

		fmt.Printf("DisableUniqueFilter: %-5t pages reported: %d (the site has 6)\n", disable, pages.Load())
	}
}
