// A stream of six tasks that each take 100ms, with and without a limit.
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/sourcegraph/conc/stream"
)

func run(label string, s *stream.Stream) {
	var active, peak atomic.Int32
	start := time.Now()
	for range 6 {
		s.Go(func() stream.Callback {
			n := active.Add(1)
			for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
			}
			time.Sleep(100 * time.Millisecond)
			active.Add(-1)
			return func() {}
		})
	}
	s.Wait()
	took := time.Since(start).Round(100 * time.Millisecond)
	fmt.Printf("%-38s most at once: %d, took about %v\n", label, peak.Load(), took)
}

func main() {
	run("stream.New()", stream.New())
	run("stream.New().WithMaxGoroutines(6)", stream.New().WithMaxGoroutines(6))
}
