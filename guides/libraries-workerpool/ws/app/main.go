// Ten jobs, a pool of three workers: how many run at once, and how long Do takes to return.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gammazero/workerpool"
)

func main() {
	pool := workerpool.New(3)

	var wg sync.WaitGroup
	var active, peak atomic.Int32
	squares := make([]int, 10)

	start := time.Now()
	for i := range squares {
		wg.Add(1)
		err := pool.Do(func() {
			defer wg.Done()

			n := active.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(50 * time.Millisecond) // pretend this is real work
			squares[i] = i * i
			active.Add(-1)
		})
		if err != nil {
			wg.Done() // never ran, so nobody else will call Done
			fmt.Println("do:", err)
		}
	}
	fmt.Println("submitting all ten took under 10ms:", time.Since(start) < 10*time.Millisecond)

	time.Sleep(10 * time.Millisecond)
	fmt.Println("waiting in the queue:", pool.WaitingQueueSize())

	wg.Wait()
	pool.StopWait()

	fmt.Println("results:", squares)
	fmt.Println("most at once:", peak.Load())
	fmt.Println("stopped:", pool.Stopped())
}
