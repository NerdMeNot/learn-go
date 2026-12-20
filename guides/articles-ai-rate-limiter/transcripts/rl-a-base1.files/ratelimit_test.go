package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimitMiddleware(t *testing.T) {
	rl := newRateLimiter(1, 2)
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
		if c := do("/items", "1.2.3.4:1000").Code; c != http.StatusOK {
			t.Fatalf("request %d: got %d", i, c)
		}
	}
	rec := do("/items", "1.2.3.4:1001") // same IP, different port
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
	if c := do("/items", "5.6.7.8:1000").Code; c != http.StatusOK {
		t.Fatalf("other IP should be unaffected, got %d", c)
	}
	if c := do("/healthz", "1.2.3.4:1000").Code; c != http.StatusOK {
		t.Fatalf("healthz should be exempt, got %d", c)
	}

	now = now.Add(time.Second) // one token refills
	if c := do("/items", "1.2.3.4:1000").Code; c != http.StatusOK {
		t.Fatalf("expected refill, got %d", c)
	}
}
