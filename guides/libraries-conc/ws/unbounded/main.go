// pool.New() has no limit until you give it one.
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/sourcegraph/conc/pool"
)

func run(label string, p *pool.Pool) {
	var active, peak atomic.Int32
	for range 20 {
		p.Go(func() {
			n := active.Add(1)
			for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
			}
			time.Sleep(50 * time.Millisecond)
			active.Add(-1)
		})
	}
	p.Wait()
	fmt.Printf("%-36s most at once: %d\n", label, peak.Load())
}

func main() {
	run("pool.New()", pool.New())
	run("pool.New().WithMaxGoroutines(3)", pool.New().WithMaxGoroutines(3))

	defer func() { fmt.Println("WithMaxGoroutines(0) panicked:", recover()) }()
	pool.New().WithMaxGoroutines(0)
}
