package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func testHandler(clk *fakeClock, logs *[]string) http.Handler {
	l := newLimiter(100, 20, clk.now)
	l.logf = func(f string, a ...any) { *logs = append(*logs, f) }
	return l.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func do(h http.Handler, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	req.RemoteAddr = "10.0.0.1:1234"
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBurstThenReject(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	key := map[string]string{"X-API-Key": "a"}
	for i := 0; i < 20; i++ {
		if c := do(h, "/items", key).Code; c != 200 {
			t.Fatalf("request %d: got %d", i, c)
		}
	}
	rec := do(h, "/items", key)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", rec.Code)
	}
	if ra := rec.Header().Get("Retry-After"); ra != "1" {
		t.Fatalf("Retry-After = %q, want 1", ra)
	}
	if !strings.Contains(rec.Body.String(), "rate limit") {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestRefillRate(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	key := map[string]string{"X-API-Key": "a"}
	for i := 0; i < 20; i++ {
		do(h, "/items", key)
	}
	clk.advance(600 * time.Millisecond) // 100/min => one token per 0.6s
	if c := do(h, "/items", key).Code; c != 200 {
		t.Fatalf("after refill got %d", c)
	}
	if c := do(h, "/items", key).Code; c != 429 {
		t.Fatalf("second got %d, want 429", c)
	}
	clk.advance(time.Hour) // refill caps at burst
	ok := 0
	for do(h, "/items", key).Code == 200 {
		ok++
	}
	if ok != 20 {
		t.Fatalf("burst after idle = %d, want 20", ok)
	}
}

func TestKeysAreIndependent(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	for i := 0; i < 25; i++ {
		do(h, "/items", map[string]string{"X-API-Key": "a"})
	}
	if c := do(h, "/items", map[string]string{"X-API-Key": "b"}).Code; c != 200 {
		t.Fatalf("other key got %d", c)
	}
}

func TestNoKeyUsesLastForwardedIP(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	// Forged leading entries must not buy a fresh bucket.
	for i := 0; i < 20; i++ {
		do(h, "/items", map[string]string{"X-Forwarded-For": "9.9.9." + string(rune('0'+i%10)) + ", 1.2.3.4"})
	}
	if c := do(h, "/items", map[string]string{"X-Forwarded-For": "7.7.7.7, 1.2.3.4"}).Code; c != 429 {
		t.Fatalf("same nginx-seen IP got %d, want 429", c)
	}
	if c := do(h, "/items", map[string]string{"X-Forwarded-For": "5.6.7.8"}).Code; c != 200 {
		t.Fatalf("different IP got %d", c)
	}
}

func TestKeyAndIPDoNotCollide(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	for i := 0; i < 25; i++ {
		do(h, "/items", map[string]string{"X-API-Key": "1.2.3.4"})
	}
	if c := do(h, "/items", map[string]string{"X-Forwarded-For": "1.2.3.4"}).Code; c != 200 {
		t.Fatalf("IP caller got %d", c)
	}
}

func TestHealthzNeverLimited(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	for i := 0; i < 200; i++ {
		if c := do(h, "/healthz", nil).Code; c != 200 {
			t.Fatalf("healthz %d got %d", i, c)
		}
	}
	// And it doesn't spend the caller's budget.
	if c := do(h, "/items", nil).Code; c != 200 {
		t.Fatalf("items after healthz got %d", c)
	}
}

func TestThrottleLogOncePerMinute(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	var logs []string
	h := testHandler(clk, &logs)
	key := map[string]string{"X-API-Key": "secret-key"}
	for i := 0; i < 100; i++ {
		do(h, "/items", key)
	}
	if len(logs) != 1 {
		t.Fatalf("logs = %d, want 1", len(logs))
	}
	clk.advance(61 * time.Second)
	for i := 0; i < 100; i++ {
		do(h, "/items", key)
	}
	if len(logs) != 2 {
		t.Fatalf("logs after a minute = %d, want 2", len(logs))
	}
}

func TestDescribeHidesKey(t *testing.T) {
	d := describe("key:secret-key")
	if strings.Contains(d, "secret") {
		t.Fatalf("describe leaked key: %q", d)
	}
	if describe("ip:1.2.3.4") != "ip:1.2.3.4" {
		t.Fatal("ip should be logged as is")
	}
}

func TestIdleEviction(t *testing.T) {
	clk := &fakeClock{t: time.Unix(1000, 0)}
	l := newLimiter(100, 20, clk.now)
	for i := 0; i < 1000; i++ {
		l.allow("key:" + string(rune('a'+i%26)) + strings.Repeat("x", i/26))
	}
	if n := len(l.buckets); n != 1000 {
		t.Fatalf("buckets = %d", n)
	}
	clk.advance(idleTTL + 2*time.Minute)
	l.allow("key:fresh")
	if n := len(l.buckets); n != 1 {
		t.Fatalf("buckets after idle = %d, want 1", n)
	}
}

func TestServerStillWorks(t *testing.T) {
	srv := httptest.NewServer(newServer())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/items", "application/json", strings.NewReader(`{"Name":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("got %d", resp.StatusCode)
	}
}
