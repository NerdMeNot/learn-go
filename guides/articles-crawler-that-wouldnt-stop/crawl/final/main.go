// The final shape: errgroup runs each level of the crawl, at most eight pages at a time.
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
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
)

const (
	workers     = 8               // pages fetched at once
	perHost     = 400             // requests a second to any one host
	pageTimeout = 2 * time.Second // the longest one page may take
)

// Result is what a crawl found.
type Result struct {
	Fetched int
	Failed  []string // pages that did not answer in time
}

type crawler struct {
	client   *http.Client
	mu       sync.Mutex
	seen     map[string]bool
	limiters map[string]*rate.Limiter
	result   Result
}

// Crawl fetches every page reachable from start, one level of links at a time, until
// there are no new pages or ctx is cancelled. When it returns, everything it started
// has stopped.
func Crawl(ctx context.Context, start string) (Result, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = workers // the default keeps 2; keep one per worker
	c := &crawler{
		client:   &http.Client{Transport: transport},
		seen:     map[string]bool{start: true},
		limiters: map[string]*rate.Limiter{},
	}
	defer c.client.CloseIdleConnections()

	level := []string{start}
	for len(level) > 0 {
		var next []string
		var g errgroup.Group
		g.SetLimit(workers)
		for _, page := range level {
			if ctx.Err() != nil {
				break
			}
			g.Go(func() error { // waits while eight are running
				found, err := c.fetch(ctx, page)
				if err != nil {
					return err
				}
				c.mu.Lock()
				defer c.mu.Unlock()
				next = append(next, found...)
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return c.result, err
		}
		if err := ctx.Err(); err != nil {
			return c.result, err
		}
		level = next
	}
	return c.result, nil
}

// fetch gets one page and returns the links on it not seen before. A page that does
// not answer in time is recorded as failed; only cancellation is an error.
func (c *crawler) fetch(ctx context.Context, page string) ([]string, error) {
	pctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()
	body, err := c.get(pctx, page)
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(err, context.DeadlineExceeded):
		c.result.Failed = append(c.result.Failed, page)
		return nil, nil
	case err != nil:
		return nil, err
	}
	c.result.Fetched++
	var found []string
	for _, l := range links.In(page, body) {
		if !c.seen[l] {
			c.seen[l] = true
			found = append(found, l)
		}
	}
	return found, nil
}

func (c *crawler) get(ctx context.Context, page string) ([]byte, error) {
	if err := c.limiter(page).Wait(ctx); err != nil {
		// Wait refuses at once, with an error of its own, when the turn would come
		// after ctx's deadline. Wait for the deadline, so the caller gets ctx's error.
		<-ctx.Done()
		return nil, ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", page, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (c *crawler) limiter(page string) *rate.Limiter {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := links.Host(page)
	if c.limiters[h] == nil {
		c.limiters[h] = rate.NewLimiter(perHost, 1)
	}
	return c.limiters[h]
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	web := fakeweb.New()
	defer web.Close()

	type outcome struct {
		r   Result
		err error
	}
	done := make(chan outcome, 1) // buffered: Crawl's goroutine never waits to hand it over
	go func() {
		r, err := Crawl(ctx, web.Start())
		done <- outcome{r, err}
	}()

	var o outcome
	select {
	case o = <-done:
	case <-ctx.Done():
		stop() // a second Ctrl-C now ends the program at once
		fmt.Println("Ctrl-C: stopping")
		select {
		case o = <-done:
		case <-time.After(2 * time.Second):
			fmt.Println("the crawl did not stop within 2s; exiting without it")
			os.Exit(1)
		}
	}

	fmt.Printf("pages fetched: %d of %d\n", o.r.Fetched, web.Pages(""))
	for _, p := range o.r.Failed {
		fmt.Printf("no answer in %v: %s\n", pageTimeout, web.Name(p))
	}
	if o.err != nil {
		fmt.Println("stopped early:", o.err)
	}
	for _, h := range []string{"a", "b", "c"} {
		fmt.Printf("host %s: busiest second within 5%% of %d: %v\n", h, perHost,
			web.BusiestSecond(h) <= perHost*105/100)
	}
}
