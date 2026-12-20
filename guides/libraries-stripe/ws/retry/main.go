package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/stripe/stripe-go/v87"
)

// This is a stand-in, not Stripe. It answers POST /v1/customers the way the
// page describes: the first two attempts fail with a 500, and a key it has
// seen before gets the same answer again (what Stripe documents for
// Idempotency-Key). Every request is written down.
type standIn struct {
	mu       sync.Mutex
	attempts int
	keys     []string
	made     map[string]string
	failures int
	mode     string
}

func (s *standIn) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts++
	key := r.Header.Get("Idempotency-Key")
	s.keys = append(s.keys, key)

	switch {
	case s.mode == "ratelimit":
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"error":{"type":"invalid_request_error","code":"rate_limit","message":"Too many requests."}}`)
		return
	case s.failures > 0:
		s.failures--
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"error":{"type":"api_error","message":"Something went wrong on our end."}}`)
		return
	}

	id, seen := s.made[key]
	if !seen {
		id = fmt.Sprintf("cus_%d", len(s.made)+1)
		s.made[key] = id
	}
	fmt.Fprintf(w, `{"id":%q,"object":"customer"}`, id)
}

func newClient(s *standIn) (*stripe.Client, func()) {
	srv := httptest.NewServer(s)
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{URL: stripe.String(srv.URL)})
	return stripe.NewClient("sk_test_123", stripe.WithBackends(backends)), srv.Close
}

func main() {
	ctx := context.Background()
	params := func() *stripe.CustomerCreateParams {
		return &stripe.CustomerCreateParams{Email: stripe.String("jenny@example.com")}
	}

	fmt.Println("1. The server fails twice, then answers")
	s := &standIn{made: map[string]string{}, failures: 2}
	sc, closeSrv := newClient(s)
	start := time.Now()
	c, err := sc.V1Customers.Create(ctx, params())
	fmt.Println("   result:", c.ID, err)
	fmt.Println("   attempts the server saw:", s.attempts)
	fmt.Println("   same Idempotency-Key on every attempt:", s.keys[0] == s.keys[1] && s.keys[1] == s.keys[2])
	fmt.Println("   took more than a second:", time.Since(start) > time.Second)
	closeSrv()

	fmt.Println("2. The same call made twice by your code")
	s = &standIn{made: map[string]string{}}
	sc, closeSrv = newClient(s)
	a, _ := sc.V1Customers.Create(ctx, params())
	b, _ := sc.V1Customers.Create(ctx, params())
	fmt.Println("   customers:", a.ID, b.ID)
	fmt.Println("   keys differ:", s.keys[0] != s.keys[1])

	fmt.Println("3. The same two calls, with a key you choose")
	p1, p2 := params(), params()
	p1.IdempotencyKey = stripe.String("signup-form-8841")
	p2.IdempotencyKey = stripe.String("signup-form-8841")
	x, _ := sc.V1Customers.Create(ctx, p1)
	y, _ := sc.V1Customers.Create(ctx, p2)
	fmt.Println("   customers:", x.ID, y.ID)
	closeSrv()

	fmt.Println("4. A 429 rate_limit")
	s = &standIn{made: map[string]string{}, mode: "ratelimit"}
	sc, closeSrv = newClient(s)
	_, err = sc.V1Customers.Create(ctx, params())
	fmt.Println("   attempts the server saw:", s.attempts)
	var serr *stripe.Error
	if errors.As(err, &serr) {
		fmt.Println("   error code:", serr.Code, "status:", serr.HTTPStatusCode)
	}
	closeSrv()
}
