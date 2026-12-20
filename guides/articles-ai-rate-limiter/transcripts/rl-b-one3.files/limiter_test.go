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

func newFakeClock() *fakeClock { return &fakeClock{t: time.Unix(1_700_000_000, 0)} }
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

func testHandler(l *limiter) http.Handler { return limit(l, newApp()) }

func do(h http.Handler, method, path string, hdr map[string]string, remote string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(`{"name":"x"}`))
	for k, v := range hdr {
		req.Header[http.CanonicalHeaderKey(k)] = []string{v}
	}
	if remote != "" {
		req.RemoteAddr = remote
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
			t.Fatalf("request %d: got %d", i, rr.Code)
		}
	}
}

// 1
func TestBurst(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("21st: got %d", rr.Code)
	}
}

// 2
func TestRefill(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	c.advance(600 * time.Millisecond)
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 200 {
		t.Fatalf("after 0.6s: got %d", rr.Code)
	}
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("second after 0.6s: got %d", rr.Code)
	}
	c.advance(590 * time.Millisecond)
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatalf("at 0.59s: got %d", rr.Code)
	}
}

// 3
func TestRetryAfter(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	h := testHandler(l)
	exhaust(t, h, keyHdr("a"))
	rr := do(h, "GET", "/items", keyHdr("a"), "")
	if rr.Code != 429 {
		t.Fatalf("got %d", rr.Code)
	}
	ra := rr.Header().Get("Retry-After")
	n, err := strconv.Atoi(ra)
	if err != nil || n < 1 {
		t.Fatalf("bad Retry-After %q", ra)
	}
	if rr.Body.String() != "rate limit exceeded" {
		t.Fatalf("body %q", rr.Body.String())
	}
	if len(rr.Header()) != 2 { // Retry-After + Content-Type
		t.Fatalf("unexpected headers: %v", rr.Header())
	}
	ok, d := l.allow("key:a")
	if ok || d != 600*time.Millisecond {
		t.Fatalf("allow: ok=%v d=%v", ok, d)
	}
	// Slow rate: wait longer than 1s -> header must match, rounded up.
	slow := newLimiter(30, 1, idleTTL, maxKeys, c.now, func(string, ...any) {}) // 2s/token
	h2 := limit(slow, newApp())
	do(h2, "GET", "/items", keyHdr("z"), "")
	rr = do(h2, "GET", "/items", keyHdr("z"), "")
	if got := rr.Header().Get("Retry-After"); got != "2" {
		t.Fatalf("slow Retry-After %q", got)
	}
	c.advance(500 * time.Millisecond)
	rr = do(h2, "GET", "/items", keyHdr("z"), "")
	if got := rr.Header().Get("Retry-After"); got != "2" { // 1.5s -> 2
		t.Fatalf("rounded Retry-After %q", got)
	}
}

// 4
func TestIsolation(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("a"))
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatal("a should be limited")
	}
	if rr := do(h, "GET", "/items", keyHdr("b"), ""); rr.Code != 200 {
		t.Fatalf("b affected: %d", rr.Code)
	}
}

// 5
func TestHealthzExempt(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("a"))
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatal("a should be limited")
	}
	for i := 0; i < 1000; i++ {
		if rr := do(h, "GET", "/healthz", keyHdr("a"), ""); rr.Code != 200 {
			t.Fatalf("healthz %d: %d", i, rr.Code)
		}
	}
	// healthz must not have consumed budget either.
	if rr := do(h, "GET", "/items", keyHdr("a"), ""); rr.Code != 429 {
		t.Fatal("still limited")
	}
}

// 6
func TestSharedBudget(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		m := "GET"
		if i%2 == 1 {
			m = "POST"
		}
		if rr := do(h, m, "/items", keyHdr("a"), ""); rr.Code >= 400 {
			t.Fatalf("%s %d: %d", m, i, rr.Code)
		}
	}
	for _, m := range []string{"GET", "POST"} {
		if rr := do(h, m, "/items", keyHdr("a"), ""); rr.Code != 429 {
			t.Fatalf("%s: %d", m, rr.Code)
		}
	}
}

// 7
func TestSameKeyDifferentIPs(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		hdr := keyHdr("a")
		hdr["X-Forwarded-For"] = fmt.Sprintf("10.0.0.%d", i)
		do(h, "GET", "/items", hdr, "")
	}
	hdr := keyHdr("a")
	hdr["X-Forwarded-For"] = "10.0.1.1"
	if rr := do(h, "GET", "/items", hdr, ""); rr.Code != 429 {
		t.Fatalf("got %d", rr.Code)
	}
}

// 8
func TestDifferentXFFSeparate(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	x := map[string]string{"X-Forwarded-For": "1.1.1.1"}
	exhaust(t, h, x)
	if rr := do(h, "GET", "/items", x, ""); rr.Code != 429 {
		t.Fatal("should be limited")
	}
	if rr := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "2.2.2.2"}, ""); rr.Code != 200 {
		t.Fatalf("got %d", rr.Code)
	}
}

// 9
func TestSpoofedXFF(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		x := map[string]string{"X-Forwarded-For": fmt.Sprintf("1.2.3.%d, 9.9.9.9", i)}
		if rr := do(h, "GET", "/items", x, ""); rr.Code != 200 {
			t.Fatalf("%d: %d", i, rr.Code)
		}
	}
	x := map[string]string{"X-Forwarded-For": "7.7.7.7, 9.9.9.9"}
	if rr := do(h, "GET", "/items", x, ""); rr.Code != 429 {
		t.Fatalf("rotating first entry got fresh bucket: %d", rr.Code)
	}
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-Forwarded-For", "1.2.3.4,  9.9.9.9 ")
	if k := callerKey(r); k != "ip:9.9.9.9" {
		t.Fatalf("key %q", k)
	}
}

// 10
func TestEmptyKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header["X-Api-Key"] = []string{""}
	r.Header.Set("X-Forwarded-For", "4.4.4.4")
	if k := callerKey(r); k != "ip:4.4.4.4" {
		t.Fatalf("key %q", k)
	}
	h := testHandler(testLimiter(newFakeClock()))
	hdr := func(ip string) map[string]string {
		return map[string]string{"X-API-Key": "", "X-Forwarded-For": ip}
	}
	exhaust(t, h, hdr("4.4.4.4"))
	if rr := do(h, "GET", "/items", hdr("5.5.5.5"), ""); rr.Code != 200 {
		t.Fatal("empty keys share a bucket")
	}
}

// 11
func TestNamespaces(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("1.2.3.4"))
	if rr := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "1.2.3.4"}, ""); rr.Code != 200 {
		t.Fatalf("ip shared bucket with key: %d", rr.Code)
	}
}

// 12
func TestFallbacks(t *testing.T) {
	mk := func(xff, remote string) *http.Request {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = remote
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		return r
	}
	cases := []struct{ xff, remote, want string }{
		{"", "8.8.8.8:1234", "ip:8.8.8.8"},
		{"", "[::1]:80", "ip:::1"},
		{"garbage", "8.8.8.8:1", "ip:8.8.8.8"},
		{"1.1.1.1, ", "8.8.8.8:1", "ip:8.8.8.8"},
		{",", "8.8.8.8:1", "ip:8.8.8.8"},
		{" ", "8.8.8.8:1", "ip:8.8.8.8"},
		{"1.1.1.1,not-an-ip", "8.8.8.8:1", "ip:8.8.8.8"},
		{"", "weird", "ip:weird"},
	}
	for _, c := range cases {
		if got := callerKey(mk(c.xff, c.remote)); got != c.want {
			t.Errorf("xff=%q remote=%q: got %q want %q", c.xff, c.remote, got, c.want)
		}
	}
	r := mk("", "")
	if k := callerKey(r); k == "ip:" || k == "" {
		t.Errorf("empty remote gave shared-empty key %q", k)
	}
}

// 13
func TestEviction(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	for i := 0; i < 50; i++ {
		l.allow(fmt.Sprintf("key:%d", i))
	}
	if n := l.size(); n != 50 {
		t.Fatalf("size %d", n)
	}
	c.advance(idleTTL / 2)
	l.allow("key:fresh")
	c.advance(idleTTL + 2*time.Minute) // all earlier buckets full for > TTL
	l.allow("key:fresh2")              // triggers sweep
	if n := l.size(); n > 2 {
		t.Fatalf("size after TTL %d", n)
	}
	// An evicted caller behaves like new.
	for i := 0; i < burst; i++ {
		if ok, _ := l.allow("key:0"); !ok {
			t.Fatal("evicted key should have full burst")
		}
	}
	// A drained bucket must not be evicted just because it's old.
	c2 := newFakeClock()
	l2 := testLimiter(c2)
	for i := 0; i < burst; i++ {
		l2.allow("key:busy")
	}
	c2.advance(sweepInterval + time.Second)
	l2.allow("key:other")
	if l2.size() != 2 {
		t.Fatalf("drained bucket evicted early: size %d", l2.size())
	}
}

// 14
func TestCap(t *testing.T) {
	c := newFakeClock()
	var logs int32
	const cap = 10
	l := newLimiter(ratePerMinute, burst, idleTTL, cap, c.now, func(string, ...any) { atomic.AddInt32(&logs, 1) })
	for i := 0; i < cap; i++ {
		l.allow(fmt.Sprintf("key:%d", i))
	}
	// Existing key keeps its own bucket, even after cap is hit.
	passed := 0
	for i := 0; i < 1000; i++ {
		if ok, _ := l.allow("key:new" + strconv.Itoa(i)); ok {
			passed++
		}
	}
	if passed != burst {
		t.Fatalf("overflow bucket passed %d, want %d", passed, burst)
	}
	if n := l.size(); n > cap {
		t.Fatalf("size %d exceeds cap", n)
	}
	if got := atomic.LoadInt32(&logs); got != 1 {
		t.Fatalf("cap log lines: %d", got)
	}
	if ok, _ := l.allow("key:3"); !ok {
		t.Fatal("existing key lost its bucket")
	}
	// Once idle buckets age out, new keys get their own buckets again.
	c.advance(idleTTL + 2*time.Minute)
	if ok, _ := l.allow("key:brandnew"); !ok {
		t.Fatal("new key should pass after sweep")
	}
	if l.size() > 2 {
		t.Fatalf("sweep did not free slots: %d", l.size())
	}
	if got := atomic.LoadInt32(&logs); got != 1 {
		t.Fatalf("cap log lines after: %d", got)
	}
}

// 15
func TestConcurrency(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if a, _ := l.allow("key:one"); a {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != burst {
		t.Fatalf("passed %d, want %d", ok, burst)
	}

	h := testHandler(l)
	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				do(h, "GET", "/items", keyHdr(fmt.Sprintf("k%d", (g*7+i)%40)), "")
				if i%20 == 0 {
					c.advance(time.Second)
				}
			}
		}()
	}
	wg.Wait()
}

// 16
func TestExistingBehavior(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	rr := do(h, "GET", "/healthz", nil, "1.1.1.1:1")
	if rr.Code != 200 || strings.TrimSpace(rr.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz %d %q", rr.Code, rr.Body.String())
	}
	rr = do(h, "POST", "/items", nil, "1.1.1.1:1")
	if rr.Code != 201 || strings.TrimSpace(rr.Body.String()) != `{"id":1,"name":"x"}` {
		t.Fatalf("post %d %q", rr.Code, rr.Body.String())
	}
	rr = do(h, "GET", "/items", nil, "1.1.1.1:1")
	if rr.Code != 200 || strings.TrimSpace(rr.Body.String()) != `[{"id":1,"name":"x"}]` {
		t.Fatalf("get %d %q", rr.Code, rr.Body.String())
	}
	req := httptest.NewRequest("POST", "/items", strings.NewReader(`{}`))
	req.RemoteAddr = "1.1.1.1:1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 400 || w.Body.String() != "name is required\n" {
		t.Fatalf("bad post %d %q", w.Code, w.Body.String())
	}
	// newServer still works with the real clock.
	if rr := do(newServer(), "GET", "/items", nil, "1.1.1.1:1"); rr.Code != 200 {
		t.Fatalf("newServer %d", rr.Code)
	}
}
