package pmap

import (
	"runtime"
	"sync"
)

// Map calls f on every item and returns the results in the items' order. The calls run
// in parallel, but never more of them at once than runtime.GOMAXPROCS(0).
func Map[T, R any](items []T, f func(T) R) []R {
	out := make([]R, len(items))
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(items)) {
		wg.Go(func() {
			for i := range next {
				out[i] = f(items[i])
			}
		})
	}
	for i := range items {
		next <- i
	}
	close(next)
	wg.Wait()
	return out
}
