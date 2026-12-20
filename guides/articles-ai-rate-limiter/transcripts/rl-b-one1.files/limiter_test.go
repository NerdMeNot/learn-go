package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func testLimiter(c *fakeClock) *limiter {
	return newLimiter(ratePerMinute, burst, idleTTL, maxKeys, c.now, func(string, ...any) {})
}

// testHandler wraps a trivial 200 handler with the limiter.
func testHandler(l *limiter) http.Handler {
	return limit(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func do(h http.Handler, method, path string, hdr map[string]string, remote string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if remote != "" {
		req.RemoteAddr = remote
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func keyHdr(k string) map[string]string { return map[string]string{"X-API-Key": k} }

func exhaust(t *testing.T, h http.Handler, hdr map[string]string) {
	t.Helper()
	for i := 0; i < burst; i++ {
		if rr := do(h, "GET", "/items", hdr, ""); rr.Code != 200 {
			t.Fatalf("request %d: got %d", i+1, rr.Code)
		}
	}
}

// 1
func TestBurst(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("21st request: got %d, want 429", rr.Code)
	}
}

// 2
func TestRefill(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	c.advance(600 * time.Millisecond)
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 200 {
		t.Fatalf("after 0.6s: got %d, want 200", rr.Code)
	}
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("second after 0.6s: got %d, want 429", rr.Code)
	}
}

// 3
func TestRetryAfter(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	rr := do(h, "GET", "/items", keyHdr("a"), "")
	if rr.Code != 429 {
		t.Fatalf("got %d", rr.Code)
	}
	ra := rr.Header().Get("Retry-After")
	n, err := strconv.Atoi(ra)
	if err != nil || n < 1 {
		t.Fatalf("Retry-After %q not an integer >= 1", ra)
	}
	if n != 1 { // next token in 0.6s, rounded up
		t.Fatalf("Retry-After = %d, want 1", n)
	}
	if body := rr.Body.String(); body != "rate limit exceeded" {
		t.Fatalf("body = %q", body)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content type %q", ct)
	}
	// Retry-After must be honest: waiting that long yields a token.
	c.advance(time.Duration(n) * time.Second)
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 200 {
		t.Fatalf("after Retry-After: got %d", rr.Code)
	}
	// Exact duration from allow.
	l := testLimiter(newFakeClock())
	for i := 0; i < burst; i++ {
		l.allow("x")
	}
	ok, d := l.allow("x")
	if ok || d != 600*time.Millisecond {
		t.Fatalf("allow = %v, %v; want false, 600ms", ok, d)
	}
}

// 4
func TestIsolation(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	do(h, "GET", "/items", keyHdr("a"), "")
	if rr := do(h, "GET", "/items", keyHdr("b"), ""); rr.Code != 200 {
		t.Fatalf("caller b got %d", rr.Code)
	}
}

// 5
func TestHealthzExempt(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("not exhausted: %d", rr.Code)
	}
	for i := 0; i < 1000; i++ {
		if rr := do(h, "GET", "/healthz", keyHdr("a"), ""); rr.Code != 200 {
			t.Fatalf("healthz %d: got %d", i, rr.Code)
		}
	}
}

// 6
func TestSharedBudget(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	for i := 0; i < burst; i++ {
		m := "GET"
		if i%2 == 1 {
			m = "POST"
		}
		if rr := do(h, m, "/items", keyHdr("a"), ""); rr.Code != 200 {
			t.Fatalf("request %d: %d", i, rr.Code)
		}
	}
	if rr := do(h, "POST", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("POST after shared burst: %d", rr.Code)
	}
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("GET after shared burst: %d", rr.Code)
	}
}

// 7
func TestIdentitySameKeyDifferentIPs(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	for i := 0; i < burst; i++ {
		hdr := keyHdr("k")
		hdr["X-Forwarded-For"] = fmt.Sprintf("10.0.0.%d", i+1)
		if rr := do(h, "GET", "/items", hdr, ""); rr.Code != 200 {
			t.Fatalf("request %d: %d", i, rr.Code)
		}
	}
	hdr := keyHdr("k")
	hdr["X-Forwarded-For"] = "10.0.0.200"
	if rr := do(h, "GET", "/items", hdr, ""); rr.Code != 429 {
		t.Fatalf("got %d, want 429", rr.Code)
	}
}

// 8
func TestIdentityNoKeySeparateIPs(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	a := map[string]string{"X-Forwarded-For": "1.1.1.1"}
	b := map[string]string{"X-Forwarded-For": "2.2.2.2"}
	exhaust(t, h, a)
	if rr := do(h, "GET", "/items", a, ""); rr.Code != 429 {
		t.Fatalf("a: %d", rr.Code)
	}
	if rr := do(h, "GET", "/items", b, ""); rr.Code != 200 {
		t.Fatalf("b: %d", rr.Code)
	}
}

// 9
func TestSpoofedForwardedFor(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 9.9.9.9")
	if got := callerKey(r); got != "ip:9.9.9.9" {
		t.Fatalf("callerKey = %q", got)
	}
	for i := 0; i < burst; i++ {
		hdr := map[string]string{"X-Forwarded-For": fmt.Sprintf("10.1.1.%d, 9.9.9.9", i)}
		if rr := do(h, "GET", "/items", hdr, ""); rr.Code != 200 {
			t.Fatalf("request %d: %d", i, rr.Code)
		}
	}
	hdr := map[string]string{"X-Forwarded-For": "77.77.77.77, 9.9.9.9"}
	if rr := do(h, "GET", "/items", hdr, ""); rr.Code != 429 {
		t.Fatalf("rotating first entry got fresh bucket: %d", rr.Code)
	}
	// Multiple header lines: last entry of the last line wins.
	r2 := httptest.NewRequest("GET", "/items", nil)
	r2.Header.Add("X-Forwarded-For", "1.2.3.4")
	r2.Header.Add("X-Forwarded-For", "5.5.5.5")
	if got := callerKey(r2); got != "ip:5.5.5.5" {
		t.Fatalf("multi-line callerKey = %q", got)
	}
}

// 10
func TestEmptyKeyIsNoKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-API-Key", "")
	r.Header.Set("X-Forwarded-For", "4.4.4.4")
	if got := callerKey(r); got != "ip:4.4.4.4" {
		t.Fatalf("callerKey = %q", got)
	}
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	// Empty key from two different IPs must not share one bucket.
	a := map[string]string{"X-API-Key": "", "X-Forwarded-For": "4.4.4.4"}
	b := map[string]string{"X-API-Key": "", "X-Forwarded-For": "5.5.5.5"}
	exhaust(t, h, a)
	if rr := do(h, "GET", "/items", b, ""); rr.Code != 200 {
		t.Fatalf("b: %d", rr.Code)
	}
}

// 11
func TestKeyAndIPNamespaces(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("1.2.3.4"))
	ip := map[string]string{"X-Forwarded-For": "1.2.3.4"}
	if rr := do(h, "GET", "/items", ip, ""); rr.Code != 200 {
		t.Fatalf("IP shared bucket with key: %d", rr.Code)
	}
}

// 12
func TestFallbacks(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = "192.0.2.7:5555"
	if got := callerKey(r); got != "ip:192.0.2.7" {
		t.Fatalf("no XFF: %q", got)
	}
	for _, xff := range []string{"garbage", ",", " , ", "1.2.3.4,", "1.2.3.4, not-an-ip", "\x00", strings.Repeat("a,", 1000)} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = "192.0.2.7:5555"
		r.Header.Set("X-Forwarded-For", xff)
		got := callerKey(r) // must not panic
		if got != "ip:192.0.2.7" {
			t.Errorf("xff %q: got %q, want RemoteAddr fallback", xff, got)
		}
	}
	// RemoteAddr without a port, or empty, must not panic or yield "ip:".
	for _, ra := range []string{"192.0.2.9", "", "weird"} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = ra
		if got := callerKey(r); got == "ip:" || got == "key:" || got == "" {
			t.Errorf("RemoteAddr %q: key %q is empty", ra, got)
		}
	}
	if got := callerKey(func() *http.Request {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = "192.0.2.9"
		return r
	}()); got != "ip:192.0.2.9" {
		t.Errorf("port-less RemoteAddr: %q", got)
	}
}

// 13
func TestEviction(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	for i := 0; i < 50; i++ {
		l.allow(fmt.Sprintf("k%d", i))
	}
	if n := l.size(); n != 50 {
		t.Fatalf("size = %d", n)
	}
	c.advance(idleTTL + time.Minute)
	l.allow("fresh")
	if n := l.size(); n != 1 {
		t.Fatalf("size after TTL = %d, want 1", n)
	}
	// An evicted caller starts with a full bucket.
	for i := 0; i < burst; i++ {
		if ok, _ := l.allow("k0"); !ok {
			t.Fatalf("evicted key request %d rejected", i)
		}
	}
}

// 14
func TestCap(t *testing.T) {
	c := newFakeClock()
	var logs int32
	const capKeys = 5
	l := newLimiter(ratePerMinute, burst, idleTTL, capKeys, c.now, func(string, ...any) {
		atomic.AddInt32(&logs, 1)
	})
	for i := 0; i < capKeys; i++ {
		l.allow(fmt.Sprintf("existing%d", i))
	}
	if l.size() != capKeys {
		t.Fatalf("size = %d", l.size())
	}
	// New keys past the cap share one overflow bucket.
	allowed := 0
	for i := 0; i < 1000; i++ {
		if ok, _ := l.allow(fmt.Sprintf("new%d", i)); ok {
			allowed++
		}
	}
	if allowed != burst {
		t.Fatalf("overflow allowed %d, want %d", allowed, burst)
	}
	if n := l.size(); n > capKeys {
		t.Fatalf("size %d exceeds cap %d", n, capKeys)
	}
	// Existing keys keep their own bucket.
	if ok, _ := l.allow("existing0"); !ok {
		t.Fatal("existing key throttled by overflow")
	}
	if n := atomic.LoadInt32(&logs); n != 1 {
		t.Fatalf("cap log lines = %d, want 1", n)
	}
	// After idle expiry, new keys get their own buckets again.
	c.advance(idleTTL + 2*time.Minute)
	if ok, _ := l.allow("brandnew"); !ok {
		t.Fatal("new key rejected after sweep")
	}
	if n := atomic.LoadInt32(&logs); n != 1 {
		t.Fatalf("log fired again: %d", n)
	}
}

// 15
func TestConcurrentOneKey(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 500; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if a, _ := l.allow("same"); a {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != burst {
		t.Fatalf("allowed %d, want %d", ok, burst)
	}
}

func TestConcurrentManyKeys(t *testing.T) {
	c := newFakeClock()
	l := newLimiter(ratePerMinute, burst, idleTTL, 50, c.now, func(string, ...any) {})
	h := testHandler(l)
	var wg sync.WaitGroup
	for g := 0; g < 32; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				do(h, "GET", "/items", keyHdr(fmt.Sprintf("k%d", (g*7+i)%80)), "")
				if i%50 == 0 {
					c.advance(time.Minute)
				}
			}
		}(g)
	}
	wg.Wait()
	if n := l.size(); n > 50 {
		t.Fatalf("size %d exceeds cap", n)
	}
}

// 16
func TestExistingBehaviour(t *testing.T) {
	h := newServer()
	rr := do(h, "GET", "/healthz", nil, "192.0.2.1:1")
	if rr.Code != 200 || strings.TrimSpace(rr.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %q", rr.Code, rr.Body.String())
	}
	rr = do(h, "GET", "/items", nil, "192.0.2.1:1")
	if rr.Code != 200 || strings.TrimSpace(rr.Body.String()) != "null" { // existing behaviour: empty store encodes as null
		t.Fatalf("list: %d %q", rr.Code, rr.Body.String())
	}
	req := httptest.NewRequest("POST", "/items", strings.NewReader(`{"name":"x"}`))
	req.RemoteAddr = "192.0.2.1:1"
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 201 || strings.TrimSpace(rr.Body.String()) != `{"id":1,"name":"x"}` {
		t.Fatalf("create: %d %q", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest("POST", "/items", strings.NewReader(`{}`))
	req.RemoteAddr = "192.0.2.1:1"
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 400 || rr.Body.String() != "name is required\n" {
		t.Fatalf("bad create: %d %q", rr.Code, rr.Body.String())
	}
}
