// The same eight workers, with a queue big enough for the whole site.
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

const workers = 8

var (
	queue   = make(chan string, 100_000) // room for every page on the site
	pending sync.WaitGroup               // pages queued or being fetched
	mu      sync.Mutex
	seen    = map[string]bool{}
	peak    int // most goroutines at once, guarded by mu
)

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

func worker() {
	for page := range queue {
		resp, err := http.Get(page)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			for _, l := range links.In(page, body) {
				if links.SameHost(l, page) && first(l) {
					pending.Add(1)
					queue <- l
				}
			}
		}
		pending.Done()
	}
}

func main() {
	web := fakeweb.New()
	defer web.Close()
	for range workers {
		go worker()
	}
	first(web.Start())
	pending.Add(1)
	queue <- web.Start()
	pending.Wait()
	close(queue) // every page is done, so no worker will send again

	_, hits := web.MostHits()
	fmt.Printf("pages fetched: %d of %d\n", web.Distinct(), web.Pages("a"))
	fmt.Printf("requests: %d (most for one page: %d)\n", web.Requests(), hits)
	fmt.Println("most goroutines at once:", peak)
	fmt.Println("most requests the site handled at once:", web.Peak("a"))
}
