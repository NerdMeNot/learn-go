package retry

import (
	"context"
	"time"
)

// Do calls f until it returns nil, at most attempts times. Before each retry it waits:
// base, then twice that, then twice again. It stops at once, with ctx.Err(), when ctx is
// cancelled, and otherwise returns f's last error.
func Do(ctx context.Context, attempts int, base time.Duration, f func() error) error {
	panic("TODO: loop; after a failure select on time.After(wait) and ctx.Done(); double wait")
}
