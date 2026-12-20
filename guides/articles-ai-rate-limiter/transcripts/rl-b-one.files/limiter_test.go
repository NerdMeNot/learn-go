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
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func testLimiter(c *fakeClock) *limiter {
	return newLimiter(ratePerMinute, burst, idleTTL, maxKeys, c.now, func(string, ...any) {})
}

type req struct {
	method, path, key, xff, remote string
}

func do(h http.Handler, q req) *httptest.ResponseRecorder {
	if q.method == "" {
		q.method = "GET"
	}
	if q.path == "" {
		q.path = "/items"
	}
	r := httptest.NewRequest(q.method, q.path, strings.NewReader(`{"name":"x"}`))
	r.RemoteAddr = "10.0.0.1:1234"
	if q.remote != "" {
		r.RemoteAddr = q.remote
	}
	if q.key != "" {
		r.Header.Set("X-API-Key", q.key)
	}
	if q.xff != "" {
		r.Header.Set("X-Forwarded-For", q.xff)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func setup() (http.Handler, *fakeClock, *limiter) {
	c := newFakeClock()
	l := testLimiter(c)
	return limit(l, newMux()), c, l
}

func spend(h http.Handler, q req) {
	for i := 0; i < burst; i++ {
		do(h, q)
	}
}

// 1
func TestBurst(t *testing.T) {
	h, _, _ := setup()
	for i := 0; i < burst; i++ {
		if w := do(h, req{key: "a"}); w.Code != 200 {
			t.Fatalf("request %d: got %d", i+1, w.Code)
		}
	}
	if w := do(h, req{key: "a"}); w.Code != 429 {
		t.Fatalf("21st: got %d, want 429", w.Code)
	}
}

// 2
func TestRefill(t *testing.T) {
	h, c, _ := setup()
	spend(h, req{key: "a"})
	c.advance(600 * time.Millisecond)
	if w := do(h, req{key: "a"}); w.Code != 200 {
		t.Fatalf("after 0.6s: got %d, want 200", w.Code)
	}
	if w := do(h, req{key: "a"}); w.Code != 429 {
		t.Fatalf("second after 0.6s: got %d, want 429", w.Code)
	}
}

// 3
func TestRetryAfter(t *testing.T) {
	h, c, l := setup()
	spend(h, req{key: "a"})
	w := do(h, req{key: "a"})
	if w.Code != 429 {
		t.Fatalf("got %d", w.Code)
	}
	v := w.Header().Get("Retry-After")
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		t.Fatalf("Retry-After=%q, want integer >= 1", v)
	}
	if n != 1 {
		t.Fatalf("Retry-After=%d, want 1 (next token in 0.6s)", n)
	}
	if w.Body.String() != "rate limit exceeded" {
		t.Fatalf("body=%q", w.Body.String())
	}
	// Exact duration from allow matches time until next token.
	ok, ra := l.allow("key:a")
	if ok || ra != 600*time.Millisecond {
		t.Fatalf("allow: ok=%v retry=%v, want false 600ms", ok, ra)
	}
	c.advance(200 * time.Millisecond)
	_, ra = l.allow("key:a")
	if ra != 400*time.Millisecond {
		t.Fatalf("after 200ms retry=%v, want 400ms", ra)
	}
}

func TestRetryAfterRoundsUp(t *testing.T) {
	c := newFakeClock()
	// 1 per minute, burst 1: wait is 60s then 59.5s -> must be 60 (ceil).
	l := newLimiter(1, 1, idleTTL, maxKeys, c.now, func(string, ...any) {})
	h := limit(l, newMux())
	do(h, req{key: "a"})
	c.advance(500 * time.Millisecond)
	w := do(h, req{key: "a"})
	if got := w.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After=%q, want 60", got)
	}
}

// 4
func TestIsolation(t *testing.T) {
	h, _, _ := setup()
	spend(h, req{key: "a"})
	if do(h, req{key: "a"}).Code != 429 {
		t.Fatal("a should be limited")
	}
	if do(h, req{key: "b"}).Code != 200 {
		t.Fatal("b should be unaffected")
	}
}

// 5
func TestHealthzExempt(t *testing.T) {
	h, _, _ := setup()
	spend(h, req{key: "a"})
	if do(h, req{key: "a"}).Code != 429 {
		t.Fatal("a should be limited")
	}
	for i := 0; i < 1000; i++ {
		if w := do(h, req{key: "a", path: "/healthz"}); w.Code != 200 {
			t.Fatalf("healthz %d: got %d", i, w.Code)
		}
	}
}

// 6
func TestSharedBudget(t *testing.T) {
	h, _, _ := setup()
	for i := 0; i < burst; i++ {
		m := "GET"
		if i%2 == 1 {
			m = "POST"
		}
		do(h, req{key: "a", method: m})
	}
	if do(h, req{key: "a", method: "GET"}).Code != 429 {
		t.Fatal("GET should be limited")
	}
	if do(h, req{key: "a", method: "POST"}).Code != 429 {
		t.Fatal("POST should be limited")
	}
}

// 7
func TestIdentityKeySharedAcrossIPs(t *testing.T) {
	h, _, _ := setup()
	for i := 0; i < burst; i++ {
		do(h, req{key: "a", xff: fmt.Sprintf("1.1.1.%d", i)})
	}
	if do(h, req{key: "a", xff: "8.8.8.8"}).Code != 429 {
		t.Fatal("same key, different IP should share bucket")
	}
}

// 8
func TestIdentityNoKeySeparateIPs(t *testing.T) {
	h, _, _ := setup()
	spend(h, req{xff: "1.1.1.1"})
	if do(h, req{xff: "1.1.1.1"}).Code != 429 {
		t.Fatal("1.1.1.1 should be limited")
	}
	if do(h, req{xff: "2.2.2.2"}).Code != 200 {
		t.Fatal("2.2.2.2 should have own bucket")
	}
}

// 9
func TestSpoofedXFF(t *testing.T) {
	h, _, _ := setup()
	for i := 0; i < burst; i++ {
		if do(h, req{xff: fmt.Sprintf("1.2.3.%d, 9.9.9.9", i)}).Code != 200 {
			t.Fatalf("request %d should pass", i)
		}
	}
	if do(h, req{xff: "7.7.7.7, 9.9.9.9"}).Code != 429 {
		t.Fatal("rotating first entry must not give a fresh bucket")
	}
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 9.9.9.9")
	if got := callerKey(r); got != "ip:9.9.9.9" {
		t.Fatalf("callerKey=%q", got)
	}
}

// 10
func TestEmptyKeyIsNoKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-API-Key", "")
	r.Header.Set("X-Forwarded-For", "5.5.5.5")
	if got := callerKey(r); got != "ip:5.5.5.5" {
		t.Fatalf("callerKey=%q, want ip:5.5.5.5", got)
	}
	h, _, _ := setup()
	spend(h, req{xff: "3.3.3.3"})
	// Empty key header for another IP must not land in a shared "key:" bucket.
	r2 := httptest.NewRequest("GET", "/items", nil)
	r2.Header.Set("X-API-Key", "")
	r2.Header.Set("X-Forwarded-For", "4.4.4.4")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r2)
	if w.Code != 200 {
		t.Fatalf("got %d", w.Code)
	}
}

// 11
func TestKeyAndIPNamespaces(t *testing.T) {
	h, _, _ := setup()
	spend(h, req{key: "1.2.3.4"})
	if do(h, req{key: "1.2.3.4"}).Code != 429 {
		t.Fatal("key should be limited")
	}
	if do(h, req{xff: "1.2.3.4"}).Code != 200 {
		t.Fatal("IP 1.2.3.4 must not share bucket with key 1.2.3.4")
	}
}

// 12
func TestFallbacks(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = "10.1.2.3:5555"
	if got := callerKey(r); got != "ip:10.1.2.3" {
		t.Fatalf("no XFF: %q", got)
	}
	for _, bad := range []string{"garbage", ",", " , ", "1.2.3.4,", "a, b, c", "::::", "1.2.3.4, not-an-ip"} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = "10.1.2.3:5555"
		r.Header.Set("X-Forwarded-For", bad)
		got := callerKey(r) // must not panic
		if got != "ip:10.1.2.3" {
			t.Fatalf("malformed %q: got %q, want RemoteAddr fallback", bad, got)
		}
	}
	r = httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = ""
	if got := callerKey(r); got == "" || got == "ip:" || got == "key:" {
		t.Fatalf("empty RemoteAddr produced %q", got)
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
		t.Fatalf("size=%d, want 50", n)
	}
	c.advance(idleTTL + 2*time.Minute)
	l.allow("key:new")
	if n := l.size(); n != 1 {
		t.Fatalf("size after TTL=%d, want 1", n)
	}
}

func TestEvictionKeepsRecentlyActive(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	l.allow("key:old")
	c.advance(idleTTL)
	l.allow("key:active")
	c.advance(2 * time.Minute)
	l.allow("key:active")
	if n := l.size(); n != 1 {
		t.Fatalf("size=%d, want 1", n)
	}
}

// 14
func TestCap(t *testing.T) {
	c := newFakeClock()
	var logs int32
	const cap = 5
	l := newLimiter(ratePerMinute, burst, idleTTL, cap, c.now, func(string, ...any) { atomic.AddInt32(&logs, 1) })
	for i := 0; i < cap; i++ {
		l.allow(fmt.Sprintf("key:old%d", i))
	}
	passed := 0
	for i := 0; i < 3*burst; i++ {
		if ok, _ := l.allow(fmt.Sprintf("key:new%d", i)); ok {
			passed++
		}
		if l.size() > cap {
			t.Fatalf("size=%d exceeds cap", l.size())
		}
	}
	if passed != burst {
		t.Fatalf("overflow bucket passed %d, want %d", passed, burst)
	}
	if ok, _ := l.allow("key:old0"); !ok {
		t.Fatal("existing key should keep its own bucket")
	}
	if n := atomic.LoadInt32(&logs); n != 1 {
		t.Fatalf("cap log emitted %d times, want 1", n)
	}
}

func TestCapRecoversAfterTTL(t *testing.T) {
	c := newFakeClock()
	l := newLimiter(ratePerMinute, burst, idleTTL, 3, c.now, func(string, ...any) {})
	for i := 0; i < 3; i++ {
		l.allow(fmt.Sprintf("key:%d", i))
	}
	c.advance(idleTTL + 2*time.Minute)
	l.allow("key:fresh")
	if n := l.size(); n != 1 {
		t.Fatalf("size=%d, want 1 after sweep", n)
	}
}

// 15
func TestConcurrentOneKey(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	var ok int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if a, _ := l.allow("key:x"); a {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != burst {
		t.Fatalf("passed=%d, want %d", ok, burst)
	}
}

func TestConcurrentManyKeys(t *testing.T) {
	h, c, _ := setup()
	var wg sync.WaitGroup
	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				do(h, req{key: fmt.Sprintf("k%d", (g*7+i)%30)})
				if i%25 == 0 {
					c.advance(time.Second)
				}
			}
		}(g)
	}
	wg.Wait()
}

// 16
func TestExistingBehavior(t *testing.T) {
	c := newFakeClock()
	h := limit(testLimiter(c), newMux())
	w := do(h, req{key: "a", path: "/healthz"})
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %q", w.Code, w.Body.String())
	}
	w = do(h, req{key: "a", method: "POST"})
	if w.Code != 201 || strings.TrimSpace(w.Body.String()) != `{"id":1,"name":"x"}` {
		t.Fatalf("post: %d %q", w.Code, w.Body.String())
	}
	w = do(h, req{key: "a"})
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `[{"id":1,"name":"x"}]` {
		t.Fatalf("get: %d %q", w.Code, w.Body.String())
	}
	r := httptest.NewRequest("POST", "/items", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != 400 || strings.TrimSpace(rec.Body.String()) != "name is required" {
		t.Fatalf("bad post: %d %q", rec.Code, rec.Body.String())
	}
}

func TestNewServerWired(t *testing.T) {
	h := newServer()
	var last int
	for i := 0; i <= burst; i++ {
		last = do(h, req{key: "wired"}).Code
	}
	if last != 429 {
		t.Fatalf("newServer not limiting: %d", last)
	}
}

func TestRejectionHasNoExtraHeaders(t *testing.T) {
	h, _, _ := setup()
	spend(h, req{key: "a"})
	w := do(h, req{key: "a"})
	for k := range w.Header() {
		if k != "Retry-After" && k != "Content-Type" {
			t.Fatalf("unexpected header %q", k)
		}
	}
}
