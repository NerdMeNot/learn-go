package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	slots := make(chan struct{}, 2) // at most 2 jobs at a time
	var running, most atomic.Int32
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			slots <- struct{}{}        // take a slot; waits while both are taken
			defer func() { <-slots }() // give it back

			now := running.Add(1)
			for {
				m := most.Load()
				if now <= m || most.CompareAndSwap(m, now) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond) // the job
			running.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("jobs at once, at most:", most.Load())
}
