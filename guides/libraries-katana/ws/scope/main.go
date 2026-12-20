package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"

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

	// Somebody else's site, reached as "localhost" rather than 127.0.0.1.
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<h1>Somebody else's site</h1>`)
	}))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	mine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprintf(w, `<a href="/about">About</a> <a href="%s/">Our partner</a>`, otherURL)
			return
		}
		fmt.Fprint(w, `<h1>About us</h1>`)
	}))
	defer mine.Close()

	for _, scope := range []string{"rdn", ""} {
		var mu sync.Mutex
		var seen []string
		options := &types.Options{
			MaxDepth:     3,
			FieldScope:   scope,
			BodyReadSize: 2 << 20,
			Timeout:      10,
			Concurrency:  5,
			Parallelism:  5,
			Strategy:     "breadth-first",
			OnResult: func(r output.Result) {
				mu.Lock()
				seen = append(seen, r.Request.URL)
				mu.Unlock()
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
		if err := crawler.Crawl(mine.URL); err != nil {
			panic(err)
		}
		crawler.Close()
		crawlerOptions.Close()

		sort.Strings(seen)
		fmt.Printf("FieldScope %q visited:\n", scope)
		for _, u := range seen {
			fmt.Println("  ", u)
		}
	}
}
