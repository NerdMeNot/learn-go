package gen

import "context"

// Count returns a channel that yields 1, 2, 3, ... up to n, and is closed after
// the last number. If ctx is cancelled first, the goroutine behind it stops
// and closes the channel, so a caller can stop reading early without leaking it.
func Count(ctx context.Context, n int) <-chan int {
	panic("TODO: make a channel, start a goroutine that defers close and selects between sending i and <-ctx.Done()")
}
