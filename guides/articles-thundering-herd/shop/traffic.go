package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// A Store is anything a product page can get a product from: the database
// itself, or one of the caches in front of it.
type Store interface {
	Get(ctx context.Context, id int) (Product, error)
}

// Tally counts what the users saw: pages served, and pages that failed, by error.
type Tally struct {
	mu     sync.Mutex
	ok     int
	failed map[string]int
}

func (t *Tally) add(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err == nil {
		t.ok++
		return
	}
	if t.failed == nil {
		t.failed = map[string]int{}
	}
	t.failed[err.Error()]++
}

func (t *Tally) String() string {
	s := fmt.Sprintf("served %d", t.ok)
	for _, e := range slices.Sorted(maps.Keys(t.failed)) {
		s += fmt.Sprintf(", failed %d (%s)", t.failed[e], e)
	}
	return s
}

// Burst sends n requests at the same instant, the worst case for a cache that
// has just expired: every goroutine waits at the line until all are ready.
func Burst(n int, request func(i int) error) *Tally {
	var t Tally
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	ready.Add(n)
	for i := range n {
		done.Go(func() {
			ready.Done()
			<-start
			t.add(request(i))
		})
	}
	ready.Wait()
	close(start)
	done.Wait()
	return &t
}

// Steady sends n requests through a fixed number of workers, like a site
// with a steady stream of visitors.
func Steady(n, workers int, request func(i int) error) *Tally {
	var t Tally
	var wg sync.WaitGroup
	next := make(chan int)
	for range workers {
		wg.Go(func() {
			for i := range next {
				t.add(request(i))
			}
		})
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
	return &t
}

// page is the product page handler, minus the HTML.
func page(ctx context.Context, s Store, id int) error {
	_, err := s.Get(ctx, id)
	return err
}

// say prints one line of a scenario, indented under the time it happened.
func say(format string, args ...any) {
	fmt.Printf("%-5s  %s\n", hhmm(), fmt.Sprintf(format, args...))
}

func more(lines ...string) {
	for _, l := range lines {
		fmt.Println(strings.Repeat(" ", 7) + l)
	}
}
