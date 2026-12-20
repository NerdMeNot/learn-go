package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// The Go way: a mutex around the shared value, or an atomic (std::atomic's
// counterpart). A channel is the other answer: one goroutine owns the value.
func main() {
	var mu sync.Mutex
	count := 0
	var hits atomic.Int64
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 1_000_000 {
				mu.Lock()
				count++
				mu.Unlock()
				hits.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("count =", count, " hits =", hits.Load())
}
