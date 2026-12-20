package pool

import (
	"context"
	"sync"
)

// Workers starts n workers (n < 1 counts as 1) that read jobs, call f on each,
// and send the result on the channel Workers returns. That channel is closed
// once every worker has returned: when jobs is closed and drained, or when
// ctx is done (then the workers stop without finishing the remaining jobs).
// No worker may be left blocked, even when nobody reads the results.
func Workers(ctx context.Context, n int, jobs <-chan int, f func(int) int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for range max(n, 1) {
		wg.Go(func() {
			for {
				var j int
				var ok bool
				select {
				case j, ok = <-jobs:
					if !ok {
						return
					}
				case <-ctx.Done():
					return
				}
				select {
				case out <- f(j):
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
