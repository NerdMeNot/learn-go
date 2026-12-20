package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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

	// A chain of pages: / -> /a -> /b -> /c
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next := map[string]string{"/": "/a", "/a": "/b", "/b": "/c"}[r.URL.Path]
		if next == "" {
			fmt.Fprint(w, `<h1>The end</h1>`)
			return
		}
		fmt.Fprintf(w, `<a href="%s">%s</a>`, next, next)
	}))
	defer site.Close()

	naive := len(os.Args) > 1 && os.Args[1] == "naive"

	var mu sync.Mutex
	var rows []string
	options := &types.Options{
		MaxDepth:     1,
		FieldScope:   "rdn",
		BodyReadSize: 2 << 20,
		Timeout:      10,
		Concurrency:  1,
		Parallelism:  1,
		Strategy:     "breadth-first",
		OnResult: func(r output.Result) {
			path := strings.TrimPrefix(r.Request.URL, site.URL)
			if path == "" {
				path = "/"
			}
			if naive {
				// Every result has a response, surely.
				fmt.Println(path, "->", r.Response.StatusCode)
				return
			}
			status := "no response"
			if r.Response != nil {
				status = fmt.Sprint(r.Response.StatusCode)
			}
			mu.Lock()
			rows = append(rows, fmt.Sprintf("%-3s status: %-11s error: %q", path, status, r.Error))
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

	sort.Strings(rows)
	for _, row := range rows {
		fmt.Println(row)
	}
}
