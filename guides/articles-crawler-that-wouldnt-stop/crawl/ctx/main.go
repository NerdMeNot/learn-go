// Cancellation all the way down: Ctrl-C cancels every wait, and each page has a deadline.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
)

const (
	workers     = 8
	pageTimeout = 2 * time.Second
)

var (
	web     *fakeweb.Web
	queue   = make(chan string, 100_000)
	pending atomic.Int64 // pages queued or being fetched
	fetched atomic.Int64

	mu      sync.Mutex
	seen    = map[string]bool{}
	limiter = map[string]*rate.Limiter{}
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

func limit(page string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()
	h := links.Host(page)
	if limiter[h] == nil {
		limiter[h] = rate.NewLimiter(400, 1)
	}
	return limiter[h]
}

// fetch gets one page. Every wait in it ends when ctx is cancelled, or after pageTimeout.
func fetch(ctx context.Context, page string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()
	if err := limit(page).Wait(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", page, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func worker(ctx context.Context) {
	for {
		var page string
		select {
		case <-ctx.Done():
			return
		case p, ok := <-queue:
			if !ok {
				return
			}
			page = p
		}
		body, err := fetch(ctx, page)
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			fmt.Printf("%s: no answer in %v, gave up\n", web.Name(page), pageTimeout)
		case err == nil:
			fetched.Add(1)
			for _, l := range links.In(page, body) {
				if first(l) {
					pending.Add(1)
					queue <- l
				}
			}
		}
		// The worker that finishes the last page closes the queue: after that, nothing
		// is queued or being fetched, so nobody can send on it again.
		if pending.Add(-1) == 0 {
			close(queue)
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	web = fakeweb.New()
	defer web.Close()
	var running sync.WaitGroup
	for range workers {
		running.Go(func() { worker(ctx) })
	}
	first(web.Start())
	pending.Add(1)
	queue <- web.Start()

	done := make(chan struct{})
	go func() { running.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		stop() // from now on, a second Ctrl-C ends the program at once
		fmt.Println("Ctrl-C: stopping")
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			fmt.Println("the workers did not stop within 2s; exiting anyway")
		}
	}

	fmt.Printf("pages fetched: %d of %d\n", fetched.Load(), web.Pages(""))
	fmt.Println("requests to c/hang the client gave up on:", web.Abandoned())
	for _, h := range []string{"a", "b", "c"} {
		fmt.Printf("host %s: busiest second within 5%% of 400: %v\n", h, web.BusiestSecond(h) <= 420)
	}
}
