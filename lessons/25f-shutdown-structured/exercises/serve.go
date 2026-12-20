package serve

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Serve runs srv on ln until ctx is done, then shuts it down gracefully,
// giving requests in flight up to grace to finish. If they take longer, it
// closes the remaining connections and returns context.DeadlineExceeded.
// It returns nil after a clean shutdown, and Serve's error if serving fails
// for another reason. It must not return before the shutdown has finished.
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, grace time.Duration) error {
	panic("TODO: run srv.Serve(ln) in a goroutine; on ctx.Done(), Shutdown with a timeout context, Close if it runs out, and wait for Serve's goroutine")
}
