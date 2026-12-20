package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var hits, lost atomic.Int64

// increment adds one with a compare-and-swap loop, and counts the attempts that lost.
func increment() {
	for {
		old := hits.Load()
		if hits.CompareAndSwap(old, old+1) {
			return
		}
		lost.Add(1) // another goroutine changed hits between the Load and the swap
	}
}

func main() {
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1_000_000 {
				increment()
			}
		})
	}
	wg.Wait()
	fmt.Println("hits:", hits.Load())
	fmt.Println("compare-and-swaps that lost and retried:", lost.Load())
}
