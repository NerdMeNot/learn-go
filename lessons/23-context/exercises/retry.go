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
	panic("TODO: loop attempts times: check ctx.Err() first, call f, return on nil; between attempts select on time.After(wait) and ctx.Done()")
}
