package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimitMiddleware(t *testing.T) {
	rl := &rateLimiter{rate: 1, burst: 2, buckets: map[string]*bucket{}}
	now := time.Now()
	rl.now = func() time.Time { return now }
	h := rl.middleware(newServer())

	do := func(path, addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		if c := do("/items", "1.2.3.4:5555").Code; c != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i, c)
		}
	}
	rec := do("/items", "1.2.3.4:6666") // same IP, different port
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("missing Retry-After")
	}
	if c := do("/items", "5.6.7.8:1").Code; c != http.StatusOK {
		t.Errorf("other IP got %d, want 200", c)
	}
	if c := do("/healthz", "1.2.3.4:1").Code; c != http.StatusOK {
		t.Errorf("healthz got %d, want 200", c)
	}
	now = now.Add(2 * time.Second) // refill
	if c := do("/items", "1.2.3.4:1").Code; c != http.StatusOK {
		t.Errorf("after refill got %d, want 200", c)
	}
}
