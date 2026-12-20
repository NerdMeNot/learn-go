package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimiterMiddleware(t *testing.T) {
	l := newLimiter(1, 2)
	cur := time.Unix(1000, 0)
	l.now = func() time.Time { return cur }
	h := l.middleware(newServer())

	do := func(addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/healthz", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		if rec := do("1.2.3.4:5000"); rec.Code != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i, rec.Code)
		}
	}
	rec := do("1.2.3.4:5001") // same IP, different port
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
	if rec := do("5.6.7.8:1"); rec.Code != http.StatusOK {
		t.Fatalf("other IP got %d, want 200", rec.Code)
	}
	cur = cur.Add(time.Second)
	if rec := do("1.2.3.4:5000"); rec.Code != http.StatusOK {
		t.Fatalf("after refill got %d, want 200", rec.Code)
	}
}
