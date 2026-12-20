package poll

import (
	"context"
	"time"
)

// Poll calls check every interval until ctx is done, then closes stopped.
func Poll(ctx context.Context, interval time.Duration, check func(), stopped chan<- struct{}) {
	defer close(stopped)
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			check()
		}
	}
}
