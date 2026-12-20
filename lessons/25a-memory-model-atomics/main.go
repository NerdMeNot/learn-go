package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Stats is shared by every request handler. Its fields are atomic, so it needs no mutex.
type Stats struct {
	requests atomic.Int64 // how many requests finished
	slowest  atomic.Int64 // the longest one, in milliseconds
}

func (s *Stats) Observe(ms int64) {
	s.requests.Add(1)
	for { // raise slowest to ms, unless another goroutine got there first
		old := s.slowest.Load()
		if ms <= old || s.slowest.CompareAndSwap(old, ms) {
			return
		}
	}
}

func main() {
	var stats Stats
	var wg sync.WaitGroup
	for w := range 4 { // four handlers at once
		wg.Go(func() {
			for i := range 1000 {
				stats.Observe(int64((i*7 + w*13) % 997)) // made-up latencies, 0 to 996ms
			}
		})
	}
	wg.Wait()
	fmt.Println("requests:", stats.requests.Load())
	fmt.Println("slowest:", stats.slowest.Load(), "ms")
}
