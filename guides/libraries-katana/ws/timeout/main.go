package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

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

	// A page that never answers, until the client gives up on it.
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer site.Close()

	var failed string
	options := &types.Options{
		MaxDepth:     1,
		FieldScope:   "rdn",
		BodyReadSize: 2 << 20,
		Timeout:      5, // seconds
		Concurrency:  1,
		Parallelism:  1,
		Strategy:     "breadth-first",
		OnResult: func(r output.Result) {
			failed = r.Error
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

	start := time.Now()
	if err := crawler.Crawl(site.URL); err != nil {
		panic(err)
	}
	fmt.Println("Timeout is 5. The crawler gave up after", time.Since(start).Round(time.Second))
	fmt.Println("error:", failed)
}
