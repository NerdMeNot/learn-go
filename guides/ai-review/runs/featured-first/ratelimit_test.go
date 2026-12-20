package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimitMiddleware(t *testing.T) {
	rl := newRateLimiter(1, 2) // 1 req/s, burst 2
	clock := time.Now()
	rl.now = func() time.Time { return clock }
	h := rl.middleware(newServer(), "/healthz")

	do := func(path, addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		if c := do("/items", "1.2.3.4:1000").Code; c != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i, c)
		}
	}
	rec := do("/items", "1.2.3.4:1001") // same IP, different port
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("missing Retry-After")
	}
	if c := do("/items", "5.6.7.8:1000").Code; c != http.StatusOK {
		t.Errorf("other IP got %d, want 200", c)
	}
	if c := do("/healthz", "1.2.3.4:1000").Code; c != http.StatusOK {
		t.Errorf("exempt path got %d, want 200", c)
	}

	clock = clock.Add(time.Second) // refill one token
	if c := do("/items", "1.2.3.4:1000").Code; c != http.StatusOK {
		t.Errorf("after refill got %d, want 200", c)
	}
}
