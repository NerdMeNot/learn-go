package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	rl := newRateLimiter(1, 2)
	clock := time.Now()
	rl.now = func() time.Time { return clock }

	if ok, _ := rl.allow("a"); !ok {
		t.Fatal("1st should pass")
	}
	if ok, _ := rl.allow("a"); !ok {
		t.Fatal("2nd should pass")
	}
	if ok, wait := rl.allow("a"); ok || wait <= 0 {
		t.Fatal("3rd should be limited")
	}
	if ok, _ := rl.allow("b"); !ok {
		t.Fatal("other client should be unaffected")
	}
	clock = clock.Add(1100 * time.Millisecond)
	if ok, _ := rl.allow("a"); !ok {
		t.Fatal("should refill after 1s")
	}
}

func TestMiddleware(t *testing.T) {
	h := newRateLimiter(0.001, 1).middleware(newServer())
	do := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = "1.2.3.4:5555"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if c := do("/items").Code; c != http.StatusOK {
		t.Fatalf("got %d", c)
	}
	rec := do("/items")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("got %d, Retry-After=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if c := do("/healthz").Code; c != http.StatusOK {
		t.Fatalf("healthz limited: %d", c)
	}
}
