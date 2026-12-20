package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"time"

	"github.com/stripe/stripe-go/v87"
)

// quiet prints what stripe-go logs, with the stand-in's address (a different
// port every run) replaced by a name.
type quiet struct{ addr string }

func (q quiet) say(format string, v ...any) {
	fmt.Println("   stripe-go logged:", strings.ReplaceAll(fmt.Sprintf(format, v...), q.addr, "http://stand-in"))
}
func (quiet) Debugf(string, ...any)            {}
func (quiet) Infof(string, ...any)             {}
func (quiet) Warnf(string, ...any)             {}
func (q quiet) Errorf(format string, v ...any) { q.say(format, v...) }

func main() {
	// A stand-in that never answers. It counts the attempts it sees and lets
	// go when the client gives up on them.
	var attempts atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}))
	defer srv.Close()

	// stripe-go's own HTTP client waits 80 seconds per attempt. This one
	// waits a third of a second, so the page doesn't take four minutes.
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		URL:           stripe.String(srv.URL),
		HTTPClient:    &http.Client{Timeout: 300 * time.Millisecond},
		LeveledLogger: quiet{addr: srv.URL},
	})
	sc := stripe.NewClient("sk_test_123", stripe.WithBackends(backends))
	params := func() *stripe.CustomerCreateParams {
		return &stripe.CustomerCreateParams{Email: stripe.String("jenny@example.com")}
	}

	fmt.Println("1. no deadline on the context")
	start := time.Now()
	_, err := sc.V1Customers.Create(context.Background(), params())
	fmt.Println("   attempts the server saw:", attempts.Load())
	fmt.Println("   took more than two seconds:", time.Since(start) > 2*time.Second)
	fmt.Println("   error:", strings.ReplaceAll(err.Error(), srv.URL, "http://stand-in"))

	fmt.Println("2. a context that gives up after half a second")
	attempts.Store(0)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start = time.Now()
	_, err = sc.V1Customers.Create(ctx, params())
	fmt.Println("   attempts the server saw:", attempts.Load())
	fmt.Println("   took less than a second:", time.Since(start) < time.Second)
	fmt.Println("   deadline exceeded:", errors.Is(err, context.DeadlineExceeded))
}
