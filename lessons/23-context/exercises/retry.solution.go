package retry

import (
	"context"
	"time"
)

// Do calls f up to attempts times, waiting `wait` between attempts, until f
// returns nil. It returns nil on the first success. If every attempt fails, it
// returns the last error. If ctx ends first (before an attempt, or during a
// wait), it stops and returns ctx.Err(). f gets ctx too, so it can stop early.
func Do(ctx context.Context, attempts int, wait time.Duration, f func(context.Context) error) error {
	var last error
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if last = f(ctx); last == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return last
}
