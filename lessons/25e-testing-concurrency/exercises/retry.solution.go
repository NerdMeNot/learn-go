package retry

import (
	"context"
	"time"
)

// Do calls f until it returns nil, at most attempts times. Before each retry it waits:
// base, then twice that, then twice again. It stops at once, with ctx.Err(), when ctx is
// cancelled, and otherwise returns f's last error.
func Do(ctx context.Context, attempts int, base time.Duration, f func() error) error {
	var err error
	wait := base
	for i := range attempts {
		if err = f(); err == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
		wait *= 2
	}
	return err
}
