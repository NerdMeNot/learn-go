// The standard library's own check (Go 1.27): the goroutineleak profile reports
// goroutines that can never wake up, found by the garbage collector.
package orders_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime/pprof"
	"testing"
	"time"

	"example.com/orders"
)

func noLeaks(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		time.Sleep(100 * time.Millisecond) // let goroutines that can finish, finish
		var report bytes.Buffer
		leaks := pprof.Lookup("goroutineleak")
		leaks.WriteTo(&report, 1)
		if n := leaks.Count(); n > 0 {
			t.Errorf("%d goroutines can never finish:\n%s", n, report.Bytes())
		}
	})
}

func TestProfileFirstQuote(t *testing.T) {
	noLeaks(t)
	if got := orders.FirstQuote(fast, slow, slow); got != 100 {
		t.Errorf("FirstQuote = %d, want 100", got)
	}
}

// The check is registered after srv.Close, so it runs while the server is still up,
// as goleak did in TestServerCleanup. The server's goroutines wait on the network,
// which can still wake them: the profile does not count them.
func TestProfileServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "175")
	}))
	t.Cleanup(srv.Close)
	noLeaks(t)
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}
