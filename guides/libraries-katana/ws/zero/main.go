package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprint(w, `<a href="/one">One</a> <a href="/two">Two</a> <a href="/three">Three</a>`)
			return
		}
		fmt.Fprintf(w, `<h1>This is %s</h1>`, r.URL.Path)
	}))
	defer site.Close()

	for _, size := range []int{0, 2 << 20} {
		var pages atomic.Int32
		options := &types.Options{
			MaxDepth:     3,
			FieldScope:   "rdn",
			BodyReadSize: size,
			Timeout:      10,
			Concurrency:  5,
			Parallelism:  5,
			Strategy:     "breadth-first",
			OnResult: func(r output.Result) {
				pages.Add(1)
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

		fmt.Printf("BodyReadSize %-7d found %d pages\n", size, pages.Load())
	}
}
