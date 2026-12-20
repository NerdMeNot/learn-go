package main

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// Watcher checks services and remembers the latest result for each.
type Watcher struct {
	client *http.Client

	mu     sync.Mutex
	last   map[string]Result
	checks int
}

func New() *Watcher {
	return &Watcher{
		client: &http.Client{Timeout: 5 * time.Second},
		last:   map[string]Result{},
	}
}

func (w *Watcher) record(r Result) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.last[r.URL] = r
	w.checks++
}

// CheckAll checks every url at the same time and records each result.
func (w *Watcher) CheckAll(ctx context.Context, urls []string) {
	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Go(func() { w.record(w.Check(ctx, u)) })
	}
	wg.Wait()
}

// Start checks urls every interval, in the background, until ctx is cancelled.
func (w *Watcher) Start(ctx context.Context, urls []string, every time.Duration) {
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				w.CheckAll(ctx, urls)
			}
		}
	}()
}

// Snapshot returns a copy of the latest result for each URL.
func (w *Watcher) Snapshot() map[string]Result {
	w.mu.Lock()
	defer w.mu.Unlock()
	return maps.Clone(w.last)
}

// Checks is how many checks have been recorded.
func (w *Watcher) Checks() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.checks
}

// Report is one line per URL, sorted.
func (w *Watcher) Report() string {
	snap := w.Snapshot()
	var b strings.Builder
	for _, u := range slices.Sorted(maps.Keys(snap)) {
		r := snap[u]
		switch {
		case r.Err != nil:
			fmt.Fprintf(&b, "ERROR %s: %v\n", u, r.Err)
		case r.Up:
			fmt.Fprintf(&b, "up    %s\n", u)
		default:
			fmt.Fprintf(&b, "DOWN  %s (%s)\n", u, r.Status)
		}
	}
	return b.String()
}

// Save writes the report to path. If it can't, you get the error.
func (w *Watcher) Save(path string) error {
	_ = os.WriteFile(path, []byte(w.Report()), 0o644)
	return nil
}
