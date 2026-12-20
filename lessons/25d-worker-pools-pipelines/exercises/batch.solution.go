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
	size = max(size, 1)
	out := make(chan []T)
	go func() {
		defer close(out)
		var batch []T
		var timer *time.Timer
		var expired <-chan time.Time // nil while the batch is empty: that case never fires

		send := func() bool {
			if timer != nil {
				timer.Stop()
			}
			expired = nil
			b := batch
			batch = nil
			select {
			case out <- b:
				return true
			case <-ctx.Done():
				return false
			}
		}

		for {
			select {
			case v, ok := <-in:
				if !ok {
					if len(batch) > 0 {
						send()
					}
					return
				}
				batch = append(batch, v)
				if len(batch) == 1 {
					timer = time.NewTimer(wait)
					expired = timer.C
				}
				if len(batch) == size && !send() {
					return
				}
			case <-expired:
				if !send() {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
