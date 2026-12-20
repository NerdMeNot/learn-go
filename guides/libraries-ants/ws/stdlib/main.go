// The same ten jobs with no library: a buffered channel is the "three at a time" rule.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	slots := make(chan struct{}, 3)

	var wg sync.WaitGroup
	var active, peak atomic.Int32
	squares := make([]int, 10)

	for i := range squares {
		slots <- struct{}{} // blocks while three jobs are already running
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()

			n := active.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(50 * time.Millisecond)
			squares[i] = i * i
			active.Add(-1)
		}()
	}
	wg.Wait()

	fmt.Println("results:", squares)
	fmt.Println("most at once:", peak.Load())
}
