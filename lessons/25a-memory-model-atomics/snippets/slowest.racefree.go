package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var slowest atomic.Int64 // the longest request so far, in milliseconds

func observe(ms int64) {
	for {
		old := slowest.Load()
		if ms <= old || slowest.CompareAndSwap(old, ms) {
			return // nothing to do, or we stored it
		}
	}
}

func main() {
	var wg sync.WaitGroup
	for _, ms := range []int64{12, 250, 31, 7, 180} {
		wg.Go(func() { observe(ms) })
	}
	wg.Wait()
	fmt.Println("slowest:", slowest.Load(), "ms")
}
