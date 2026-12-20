// A weighted semaphore as a memory budget: each job acquires as many units
// as the megabytes it needs, and the total in use never passes 100.
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/semaphore"
)

func main() {
	const budgetMB = 100
	sem := semaphore.NewWeighted(budgetMB)
	ctx := context.Background()

	var inUse, peak atomic.Int64
	var wg sync.WaitGroup
	for _, mb := range []int64{60, 30, 30, 20, 50, 10, 80, 40} {
		wg.Go(func() {
			if err := sem.Acquire(ctx, mb); err != nil {
				fmt.Println("acquire:", err)
				return
			}
			defer sem.Release(mb)

			n := inUse.Add(mb)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond) // the job's work
			inUse.Add(-mb)
		})
	}
	wg.Wait()

	fmt.Println("jobs asked for 320 MB in all; budget", budgetMB, "MB")
	fmt.Println("peak in use at once:", peak.Load(), "MB, within budget:", peak.Load() <= budgetMB)
}
