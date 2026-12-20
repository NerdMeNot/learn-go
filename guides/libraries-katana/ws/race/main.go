package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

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

	// A front page that links to 40 others, each with its own text.
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			fmt.Fprintf(w, `<h1>This is %s</h1>`, r.URL.Path)
			return
		}
		for i := range 40 {
			fmt.Fprintf(w, `<a href="/page/%d">page %d</a> `, i, i)
		}
	}))
	defer site.Close()

	var urls []string
	options := &types.Options{
		MaxDepth:     2,
		FieldScope:   "rdn",
		BodyReadSize: 2 << 20,
		Timeout:      10,
		Concurrency:  10,
		Parallelism:  10,
		Strategy:     "breadth-first",
		OnResult: func(r output.Result) {
			urls = append(urls, r.Request.URL)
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
	fmt.Println("the site has 41 pages, OnResult collected", len(urls))
}
