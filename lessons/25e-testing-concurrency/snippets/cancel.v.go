package poll

import (
	"context"
	"time"
)

// Every calls f once a second until ctx is cancelled, then closes done.
func Every(ctx context.Context, f func()) (done <-chan struct{}) {
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				f()
			case <-ctx.Done():
				return
			}
		}
	}()
	return finished
}
