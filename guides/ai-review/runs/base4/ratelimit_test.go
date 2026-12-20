package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimitMiddleware(t *testing.T) {
	rl := &rateLimiter{rate: 1, burst: 2, clients: map[string]*bucket{}}
	clock := time.Unix(1000, 0)
	rl.now = func() time.Time { return clock }
	h := rl.middleware(newServer())

	do := func(path, ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		if c := do("/items", "1.1.1.1").Code; c != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i, c)
		}
	}
	rec := do("/items", "1.1.1.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("missing Retry-After")
	}
	if c := do("/items", "2.2.2.2").Code; c != http.StatusOK {
		t.Errorf("other IP got %d, want 200", c)
	}
	if c := do("/healthz", "1.1.1.1").Code; c != http.StatusOK {
		t.Errorf("healthz got %d, want 200", c)
	}
	clock = clock.Add(time.Second)
	if c := do("/items", "1.1.1.1").Code; c != http.StatusOK {
		t.Errorf("after refill got %d, want 200", c)
	}
}
