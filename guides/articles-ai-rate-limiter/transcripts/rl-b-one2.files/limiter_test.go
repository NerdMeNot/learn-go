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

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func testLimiter(clk *fakeClock) *limiter {
	return newLimiter(ratePerMinute, burst, idleTTL, maxKeys, clk.now, func(string, ...any) {})
}

// do sends a request through the full handler and returns the recorder.
func do(h http.Handler, method, path string, hdr map[string]string, remote string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if remote != "" {
		req.RemoteAddr = remote
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func keyHdr(k string) map[string]string { return map[string]string{"X-API-Key": k} }

func testHandler(l *limiter) http.Handler { return newServerWith(l) }

// 1
func TestBurst(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 200 {
			t.Fatalf("request %d: got %d", i+1, c)
		}
	}
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 429 {
		t.Fatalf("request %d: got %d, want 429", burst+1, c)
	}
}

// 2
func TestRefill(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", keyHdr("a"), "")
	}
	clk.advance(600 * time.Millisecond)
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 200 {
		t.Fatalf("after 0.6s: got %d, want 200", c)
	}
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 429 {
		t.Fatalf("second after 0.6s: got %d, want 429", c)
	}
	// 100 per minute: a full minute yields exactly 100 more (capped by burst afterwards).
	clk.advance(590 * time.Millisecond)
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 429 {
		t.Fatalf("0.59s: got %d, want 429", c)
	}
	clk.advance(10 * time.Millisecond)
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 200 {
		t.Fatalf("1.2s total: got %d, want 200", c)
	}
}

// 3
func TestRetryAfter(t *testing.T) {
	clk := newFakeClock()
	l := testLimiter(clk)
	h := testHandler(l)
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", keyHdr("a"), "")
	}
	rec := do(h, "GET", "/items", keyHdr("a"), "")
	if rec.Code != 429 {
		t.Fatalf("got %d", rec.Code)
	}
	ra := rec.Header().Get("Retry-After")
	n, err := strconv.Atoi(ra)
	if err != nil || n < 1 {
		t.Fatalf("Retry-After = %q, want integer >= 1", ra)
	}
	if n != 1 {
		t.Fatalf("Retry-After = %d, want 1 (0.6s rounded up)", n)
	}
	if body := rec.Body.String(); body != "rate limit exceeded" {
		t.Fatalf("body = %q", body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content-type = %q", ct)
	}
	for k := range rec.Header() {
		if k != "Retry-After" && k != "Content-Type" {
			t.Fatalf("unexpected header %q", k)
		}
	}

	// Exact wait from the limiter, and it shrinks as time passes.
	l2 := testLimiter(clk)
	for i := 0; i < burst; i++ {
		l2.allow("k")
	}
	ok, wait := l2.allow("k")
	if ok || wait != 600*time.Millisecond {
		t.Fatalf("ok=%v wait=%v, want false, 600ms", ok, wait)
	}
	clk.advance(250 * time.Millisecond)
	_, wait = l2.allow("k")
	if wait != 350*time.Millisecond {
		t.Fatalf("wait=%v, want 350ms", wait)
	}
}

func TestRetryAfterRoundsUp(t *testing.T) {
	clk := newFakeClock()
	// 1 per minute, burst 1: wait is 60s, then 59.5s must round up to 60.
	l := newLimiter(1, 1, idleTTL, maxKeys, clk.now, func(string, ...any) {})
	h := limit(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	do(h, "GET", "/x", keyHdr("a"), "")
	clk.advance(500 * time.Millisecond)
	rec := do(h, "GET", "/x", keyHdr("a"), "")
	if got := rec.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After = %q, want 60", got)
	}
}

// 4
func TestIsolation(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst+5; i++ {
		do(h, "GET", "/items", keyHdr("a"), "")
	}
	if c := do(h, "GET", "/items", keyHdr("b"), "").Code; c != 200 {
		t.Fatalf("B got %d", c)
	}
}

// 5
func TestHealthzNeverThrottled(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst+1; i++ {
		do(h, "GET", "/items", keyHdr("a"), "")
	}
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 429 {
		t.Fatalf("precondition: got %d", c)
	}
	for i := 0; i < 1000; i++ {
		if c := do(h, "GET", "/healthz", keyHdr("a"), "").Code; c != 200 {
			t.Fatalf("healthz %d: got %d", i, c)
		}
	}
	// healthz must not have consumed the budget either.
	clk.advance(600 * time.Millisecond)
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 200 {
		t.Fatalf("after refill: got %d", c)
	}
}

// 6
func TestSharedBudget(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		method := "GET"
		if i%2 == 1 {
			method = "POST"
		}
		do(h, method, "/items", keyHdr("a"), "")
	}
	if c := do(h, "GET", "/items", keyHdr("a"), "").Code; c != 429 {
		t.Fatalf("GET: got %d", c)
	}
	if c := do(h, "POST", "/items", keyHdr("a"), "").Code; c != 429 {
		t.Fatalf("POST: got %d", c)
	}
}

// 7
func TestSameKeyDifferentIPs(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		hdr := keyHdr("a")
		hdr["X-Forwarded-For"] = fmt.Sprintf("10.0.0.%d", i)
		do(h, "GET", "/items", hdr, fmt.Sprintf("192.168.0.%d:1234", i))
	}
	hdr := keyHdr("a")
	hdr["X-Forwarded-For"] = "10.9.9.9"
	if c := do(h, "GET", "/items", hdr, "172.16.0.1:1").Code; c != 429 {
		t.Fatalf("got %d, want 429", c)
	}
}

// 8
func TestNoKeyDifferentXFF(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	xff := func(v string) map[string]string { return map[string]string{"X-Forwarded-For": v} }
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", xff("1.1.1.1"), "")
	}
	if c := do(h, "GET", "/items", xff("1.1.1.1"), "").Code; c != 429 {
		t.Fatalf("same IP: got %d", c)
	}
	if c := do(h, "GET", "/items", xff("2.2.2.2"), "").Code; c != 200 {
		t.Fatalf("other IP: got %d", c)
	}
}

// 9
func TestSpoofedXFFUsesLastEntry(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", map[string]string{"X-Forwarded-For": fmt.Sprintf("1.2.3.%d, 9.9.9.9", i)}, "")
	}
	if c := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "7.7.7.7, 9.9.9.9"}, "").Code; c != 429 {
		t.Fatalf("rotating first entry got fresh bucket: %d", c)
	}
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 9.9.9.9")
	if got := callerKey(r); got != "ip:9.9.9.9" {
		t.Fatalf("callerKey = %q", got)
	}
	// Multiple header lines: last line's last entry wins.
	r = httptest.NewRequest("GET", "/items", nil)
	r.Header.Add("X-Forwarded-For", "1.2.3.4")
	r.Header.Add("X-Forwarded-For", "5.5.5.5, 9.9.9.9")
	if got := callerKey(r); got != "ip:9.9.9.9" {
		t.Fatalf("multi-line callerKey = %q", got)
	}
}

// 10
func TestEmptyKeyTreatedAsNoKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-API-Key", "")
	r.Header.Set("X-Forwarded-For", "4.4.4.4")
	if got := callerKey(r); got != "ip:4.4.4.4" {
		t.Fatalf("callerKey = %q", got)
	}
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", map[string]string{"X-API-Key": "", "X-Forwarded-For": "4.4.4.4"}, "")
	}
	if c := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "5.5.5.5"}, "").Code; c != 200 {
		t.Fatalf("empty-key callers leaked into a shared bucket: %d", c)
	}
}

// 11
func TestKeyAndIPNamespaces(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", keyHdr("1.2.3.4"), "")
	}
	if c := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "1.2.3.4"}, "").Code; c != 200 {
		t.Fatalf("IP shared bucket with key: %d", c)
	}
}

// 12
func TestFallbacks(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = "8.8.8.8:5555"
	if got := callerKey(r); got != "ip:8.8.8.8" {
		t.Fatalf("no XFF: %q", got)
	}
	for _, bad := range []string{"", " ", ",", "garbage", "1.2.3.4,", "1.2.3.4, , ", "\x00", "[::1"} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = "8.8.8.8:5555"
		r.Header.Set("X-Forwarded-For", bad)
		if got := callerKey(r); got != "ip:8.8.8.8" {
			t.Errorf("XFF %q: callerKey = %q, want RemoteAddr fallback", bad, got)
		}
	}
	// RemoteAddr without a port, or empty, must not panic or yield an empty key.
	for _, ra := range []string{"8.8.8.8", "", "garbage"} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = ra
		if got := callerKey(r); got == "" || got == "ip:" {
			t.Errorf("RemoteAddr %q: empty key %q", ra, got)
		}
	}
}

// 13
func TestEviction(t *testing.T) {
	clk := newFakeClock()
	l := testLimiter(clk)
	for i := 0; i < 50; i++ {
		l.allow(fmt.Sprintf("k%d", i))
	}
	if n := l.size(); n != 50 {
		t.Fatalf("size = %d", n)
	}
	clk.advance(idleTTL / 2)
	l.allow("fresh")
	if n := l.size(); n != 51 {
		t.Fatalf("size before TTL = %d, want 51", n)
	}
	clk.advance(idleTTL/2 + 2*time.Minute)
	l.allow("trigger")
	// The 50 old keys are idle past the TTL; "fresh" and "trigger" remain.
	if n := l.size(); n != 2 {
		t.Fatalf("size after TTL = %d, want 2", n)
	}
	// An evicted key starts with a full bucket.
	for i := 0; i < burst; i++ {
		if ok, _ := l.allow("k0"); !ok {
			t.Fatalf("evicted key request %d rejected", i+1)
		}
	}
}

// 14
func TestCap(t *testing.T) {
	clk := newFakeClock()
	var logs int32
	const capKeys = 10
	l := newLimiter(ratePerMinute, burst, idleTTL, capKeys, clk.now, func(string, ...any) { atomic.AddInt32(&logs, 1) })

	for i := 0; i < capKeys; i++ {
		l.allow(fmt.Sprintf("real%d", i))
	}
	if atomic.LoadInt32(&logs) != 0 {
		t.Fatal("logged before cap exceeded")
	}
	// New keys past the cap share one overflow bucket.
	passed := 0
	for i := 0; i < 5*burst; i++ {
		if ok, _ := l.allow(fmt.Sprintf("junk%d", i)); ok {
			passed++
		}
	}
	if passed != burst {
		t.Fatalf("overflow passed %d, want %d", passed, burst)
	}
	if n := l.size(); n > capKeys {
		t.Fatalf("size = %d exceeds cap %d", n, capKeys)
	}
	// Existing keys keep their own buckets.
	if ok, _ := l.allow("real3"); !ok {
		t.Fatal("existing key throttled by overflow")
	}
	if got := atomic.LoadInt32(&logs); got != 1 {
		t.Fatalf("cap log emitted %d times, want 1", got)
	}
	// After idle keys expire, new keys get their own buckets again.
	clk.advance(idleTTL + 2*time.Minute)
	if ok, _ := l.allow("newcomer"); !ok {
		t.Fatal("newcomer rejected after sweep freed space")
	}
	if n := l.size(); n > capKeys {
		t.Fatalf("size = %d exceeds cap", n)
	}
}

// 15
func TestConcurrencySameKey(t *testing.T) {
	clk := newFakeClock()
	l := testLimiter(clk)
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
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
		t.Fatalf("%d passed, want %d", ok, burst)
	}
}

func TestConcurrencyManyKeys(t *testing.T) {
	clk := newFakeClock()
	l := newLimiter(ratePerMinute, burst, idleTTL, 100, clk.now, func(string, ...any) {})
	h := testHandler(l)
	var wg sync.WaitGroup
	for g := 0; g < 32; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				do(h, "GET", "/items", keyHdr(fmt.Sprintf("k%d", (g*7+i)%300)), "")
				if i%50 == 0 {
					clk.advance(time.Minute)
				}
			}
		}(g)
	}
	wg.Wait()
	if n := l.size(); n > 100 {
		t.Fatalf("size %d exceeds cap", n)
	}
}

// 16
func TestExistingBehaviour(t *testing.T) {
	clk := newFakeClock()
	h := testHandler(testLimiter(clk))
	rec := do(h, "GET", "/healthz", nil, "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(h, "GET", "/items", keyHdr("a"), "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `null` {
		t.Fatalf("empty list: %d %q", rec.Code, rec.Body.String())
	}
	req := httptest.NewRequest("POST", "/items", strings.NewReader(`{"Name":"x"}`))
	req.Header.Set("X-API-Key", "a")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 201 || strings.TrimSpace(rec.Body.String()) != `{"id":1,"name":"x"}` {
		t.Fatalf("create: %d %q", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest("POST", "/items", strings.NewReader(`{}`))
	req.Header.Set("X-API-Key", "a")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 400 || strings.TrimSpace(rec.Body.String()) != "name is required" {
		t.Fatalf("bad create: %d %q", rec.Code, rec.Body.String())
	}
	// newServer() keeps its signature and is limited with real constants.
	var _ http.Handler = newServer()
}
