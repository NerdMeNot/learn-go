package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Limiter lets at most limit requests in.
type Limiter struct {
	limit int64
	used  atomic.Int64
}

func (l *Limiter) Allow() bool {
	for {
		n := l.used.Load()
		if n >= l.limit {
			return false
		}
		if l.used.CompareAndSwap(n, n+1) { // only if no one else took a place since the Load
			return true
		}
	}
}

// together runs f on n goroutines that start at the same moment, and waits for them.
func together(n int, f func()) {
	var ready atomic.Int32
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			ready.Add(1)
			for ready.Load() < int32(n) { // wait for the others
			}
			f()
		})
	}
	wg.Wait()
}

func main() {
	over := 0
	for range 1000 {
		l := &Limiter{limit: 100}
		var admitted atomic.Int64
		together(4, func() { // four handlers, 100 requests each
			for range 100 {
				if l.Allow() {
					admitted.Add(1)
				}
			}
		})
		if admitted.Load() > 100 {
			over++
		}
	}
	fmt.Println("rounds that let in more than 100 requests:", over, "of 1000")
}
