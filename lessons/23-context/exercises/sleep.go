package wait

import (
	"context"
	"time"
)

// Sleep waits for d, or less if ctx is done first. It returns nil after a full
// wait, and ctx.Err() when the context ended the wait early. A context that is
// already done returns at once.
func Sleep(ctx context.Context, d time.Duration) error {
	panic("TODO: make a time.NewTimer(d), defer its Stop, then select on the timer's channel and ctx.Done()")
}
