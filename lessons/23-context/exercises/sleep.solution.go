package wait

import (
	"context"
	"time"
)

// Sleep waits for d, or less if ctx is done first. It returns nil after a full
// wait, and ctx.Err() when the context ended the wait early. A context that is
// already done returns at once.
func Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
