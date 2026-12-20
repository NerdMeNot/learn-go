// Package leaky is the Ctrl-C crawler as a function a server could call, with a shortcut
// for stopping: when ctx is done, return at once instead of waiting for the workers.
package leaky

import (
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"

	"example.com/crawl/links"
)

const workers = 8

// Crawl crawls from start until every page is fetched or ctx is done, and returns how
// many pages it fetched.
func Crawl(ctx context.Context, start string) int {
	queue := make(chan string, 100_000)
	var pending sync.WaitGroup
	var fetched atomic.Int64
	var mu sync.Mutex
	seen := map[string]bool{start: true}

	for range workers {
		go func() {
			for page := range queue {
				resp, err := http.Get(page)
				if err == nil {
					body, _ := io.ReadAll(resp.Body)
					resp.Body.Close()
					fetched.Add(1)
					for _, l := range links.In(page, body) {
						mu.Lock()
						isNew := !seen[l]
						seen[l] = true
						mu.Unlock()
						if isNew {
							pending.Add(1)
							queue <- l
						}
					}
				}
				pending.Done()
			}
		}()
	}
	pending.Add(1)
	queue <- start

	done := make(chan struct{})
	go func() { pending.Wait(); close(done) }()
	select {
	case <-done:
		close(queue)
	case <-ctx.Done(): // the shortcut: don't wait for anyone
	}
	return int(fetched.Load())
}
