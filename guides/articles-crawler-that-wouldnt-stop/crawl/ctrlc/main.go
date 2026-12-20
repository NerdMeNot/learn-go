// Ctrl-C should stop the crawl and still print what it found.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"

	"golang.org/x/time/rate"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
)

const workers = 8

var (
	queue    = make(chan string, 100_000)
	pending  sync.WaitGroup
	fetched  atomic.Int64
	stopping atomic.Bool // set by Ctrl-C: queue no new pages

	mu      sync.Mutex
	seen    = map[string]bool{}
	limiter = map[string]*rate.Limiter{} // one per host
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

// limit returns the host's rate limiter, making it the first time the host is seen.
func limit(page string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()
	h := links.Host(page)
	if limiter[h] == nil {
		limiter[h] = rate.NewLimiter(400, 1) // 400 a second, one at a time
	}
	return limiter[h]
}

func worker() {
	for page := range queue {
		limit(page).Wait(context.Background())
		resp, err := http.Get(page)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if n := fetched.Add(1); n%500 == 0 {
				fmt.Println("fetched", n)
			}
			for _, l := range links.In(page, body) {
				if !stopping.Load() && first(l) {
					pending.Add(1)
					queue <- l
				}
			}
		}
		pending.Done()
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		stopping.Store(true)
		fmt.Printf("Ctrl-C: no new pages. Finishing the %d already queued.\n", len(queue))
	}()

	web := fakeweb.New()
	defer web.Close()
	for range workers {
		go worker()
	}
	first(web.Start())
	pending.Add(1)
	queue <- web.Start()
	pending.Wait()
	close(queue)

	fmt.Printf("pages fetched: %d of %d\n", fetched.Load(), web.Pages(""))
	for _, h := range []string{"a", "b", "c"} {
		fmt.Printf("host %s: busiest second %d requests\n", h, web.BusiestSecond(h))
	}
}
