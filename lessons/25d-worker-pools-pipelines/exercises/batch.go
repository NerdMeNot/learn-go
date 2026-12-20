package batch

import (
	"context"
	"time"
)

// Batch groups the values from in into slices of up to size values (size < 1
// counts as 1). A batch is sent when it is full, or when wait has passed
// since its first value arrived, whichever comes first; when in is closed,
// what is left is sent and the output is closed. No empty batch is ever
// sent. When ctx is done, Batch stops and closes the output without blocking.
func Batch[T any](ctx context.Context, in <-chan T, size int, wait time.Duration) <-chan []T {
	panic("TODO: one goroutine with a for-select over in, a timer channel that is nil while the batch is empty, and ctx.Done()")
}
