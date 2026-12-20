// Bounded: eight workers take pages from a queue and put the links they find back on it.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
	"example.com/crawl/stats"
)

const workers = 8

var (
	queue   = make(chan string, 100)
	pending sync.WaitGroup // pages queued or being fetched
	mu      sync.Mutex
	seen    = map[string]bool{}
)

func first(page string) bool {
	mu.Lock()
	defer mu.Unlock()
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
	for range workers {
		go worker()
	}
	first(web.Start())
	pending.Add(1)
	queue <- web.Start()

	go watchdog(web)
	pending.Wait()
	close(queue) // every page is done, so no worker will send again
	fmt.Println("pages fetched:", web.Distinct())
}

// watchdog reports and stops the program if no page has been fetched for a second.
func watchdog(web *fakeweb.Web) {
	last := -1
	for range time.Tick(time.Second) {
		n := web.Requests()
		if n != last {
			last = n
			continue
		}
		fmt.Printf("no progress for 1s. pages fetched: %d of %d, queue: %d of %d\n",
			n, web.Pages("a"), len(queue), cap(queue))
		stats.Where(os.Stdout)
		os.Exit(1)
	}
}
