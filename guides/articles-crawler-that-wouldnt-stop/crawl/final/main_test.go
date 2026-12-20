package main

import (
	"context"
	"errors"
	"io"
	"runtime/pprof"
	"testing"
	"time"

	"go.uber.org/goleak"

	"example.com/crawl/fakeweb"
)

// leaked is how many goroutines can never wake up, from the goroutineleak profile.
func leaked() int {
	p := pprof.Lookup("goroutineleak")
	p.WriteTo(io.Discard, 0)
	return p.Count()
}

func TestCrawlWholeSite(t *testing.T) {
	defer goleak.VerifyNone(t)
	web := fakeweb.New()
	defer web.Close()

	r, err := Crawl(context.Background(), web.Start())
	if err != nil {
		t.Fatal(err)
	}
	if r.Fetched != web.Pages("")-1 || len(r.Failed) != 1 || web.Name(r.Failed[0]) != "c/hang" {
		t.Fatalf("fetched %d, failed %v", r.Fetched, r.Failed)
	}
	if n := leaked(); n != 0 {
		t.Errorf("%d goroutines can never wake up", n)
	}
}

func TestCrawlStopsWhenCancelled(t *testing.T) {
	defer goleak.VerifyNone(t)
	web := fakeweb.New()
	defer web.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err := Crawl(ctx, web.Start())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the context's deadline", err)
	}
	if late := time.Since(deadline(ctx)); late > 100*time.Millisecond {
		t.Errorf("Crawl returned %v after the deadline", late)
	}
	if n := leaked(); n != 0 {
		t.Errorf("%d goroutines can never wake up", n)
	}
}

func deadline(ctx context.Context) time.Time {
	d, _ := ctx.Deadline()
	return d
}
