// goleak: fail a test if goroutines it started are still running when it ends.
package orders_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/orders"
	"go.uber.org/goleak"
)

func fast() int { return 100 }
func slow() int { time.Sleep(10 * time.Millisecond); return 120 }

func TestFirstQuote(t *testing.T) {
	defer goleak.VerifyNone(t)
	if got := orders.FirstQuote(fast, slow, slow); got != 100 {
		t.Errorf("FirstQuote = %d, want 100", got)
	}
}

func TestFirstQuoteFixed(t *testing.T) {
	defer goleak.VerifyNone(t)
	if got := orders.FirstQuoteFixed(fast, slow, slow); got != 100 {
		t.Errorf("FirstQuoteFixed = %d, want 100", got)
	}
}

// The server is closed by t.Cleanup, which runs after the deferred VerifyNone.
func TestServerCleanup(t *testing.T) {
	defer goleak.VerifyNone(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "175")
	}))
	t.Cleanup(srv.Close)
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

// The fix: register the check with t.Cleanup before the server's Close. Cleanups run
// last-registered first, so the server is closed before goroutines are counted.
func TestServerCleanupFixed(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t) })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "175")
	}))
	t.Cleanup(srv.Close)
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}
