package leaky

import (
	"context"
	"io"
	"runtime/pprof"
	"testing"
	"time"

	"go.uber.org/goleak"

	"example.com/crawl/fakeweb"
)

// leaked asks the runtime how many goroutines can never wake up (new in Go 1.27).
// Writing the profile runs the garbage collection that finds them; Count reads the result.
func leaked() int {
	p := pprof.Lookup("goroutineleak")
	p.WriteTo(io.Discard, 0)
	return p.Count()
}

// TestLeakProfile cancels a crawl and asks the goroutineleak profile what it left behind.
func TestLeakProfile(t *testing.T) {
	web := fakeweb.New()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	Crawl(ctx, web.Start())
	t.Log("Crawl returned. Goroutines that can never wake up:", leaked())

	web.Close() // c/hang finally answers, and every other request now fails fast
	time.Sleep(500 * time.Millisecond)
	t.Log("The fake web closed. Goroutines that can never wake up:", leaked())
}

// TestCrawlStops checks that nothing Crawl started is still running when it returns.
func TestCrawlStops(t *testing.T) {
	defer goleak.VerifyNone(t)
	web := fakeweb.New()
	defer web.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	Crawl(ctx, web.Start())
}
