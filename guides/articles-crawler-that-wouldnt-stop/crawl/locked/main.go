// The same crawler, with a mutex around the map of pages already seen.
package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
	"example.com/crawl/stats"
)

var (
	wg   sync.WaitGroup
	mu   sync.Mutex
	seen = map[string]bool{}
	peak int // most goroutines seen at once, also guarded by mu
)

// first reports whether this is the first time page has been seen.
func first(page string) bool {
	mu.Lock()
	defer mu.Unlock()
	peak = max(peak, stats.Goroutines())
	if seen[page] {
		return false
	}
	seen[page] = true
	return true
}

func crawl(page string) {
	defer wg.Done()
	resp, err := http.Get(page)
	if err != nil {
		fmt.Println(err)
		return
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, l := range links.In(page, body) {
		if links.SameHost(l, page) && first(l) {
			wg.Add(1)
			go crawl(l)
		}
	}
}

func main() {
	web := fakeweb.New()
	defer web.Close()
	first(web.Start())
	wg.Add(1)
	go crawl(web.Start())
	wg.Wait()

	page, hits := web.MostHits()
	fmt.Printf("pages fetched: %d of %d\n", web.Distinct(), web.Pages("a"))
	fmt.Printf("requests: %d (most for one page: %d, %s)\n", web.Requests(), hits, page)
	fmt.Println("most goroutines at once:", peak)
	fmt.Println("most requests the site handled at once:", web.Peak("a"))
}
