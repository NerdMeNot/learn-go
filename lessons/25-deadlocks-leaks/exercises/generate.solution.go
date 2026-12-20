package gen

import "context"

// Count returns a channel that yields 1, 2, 3, ... up to n, and is closed after
// the last number. If ctx is cancelled first, the goroutine behind it stops
// and closes the channel, so a caller can stop reading early without leaking it.
func Count(ctx context.Context, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
