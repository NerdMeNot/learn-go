// SetLimit(3): at most three functions run at once; Go blocks until a slot
// is free. The peak is measured, not assumed.
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	var active, peak atomic.Int32

	var g errgroup.Group
	g.SetLimit(3)
	start := time.Now()
	for range 12 {
		g.Go(func() error {
			n := active.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
			active.Add(-1)
			return nil
		})
	}
	g.Wait()

	fmt.Println("tasks: 12, limit: 3, peak running at once:", peak.Load())
	// 12 tasks of 20ms, 3 at a time: at least 4 rounds.
	fmt.Println("took at least 80ms:", time.Since(start) >= 80*time.Millisecond)
}
