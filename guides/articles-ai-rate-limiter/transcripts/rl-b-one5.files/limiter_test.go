package main

import (
	"fmt"
	"io"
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

type logCounter struct{ n atomic.Int32 }

func (l *logCounter) logf(string, ...any) { l.n.Add(1) }

func newTestLimiter(c *fakeClock) *limiter {
	return newLimiter(ratePerMinute, burst, idleTTL, maxKeys, c.now, (&logCounter{}).logf)
}

func testHandler(l *limiter) http.Handler { return limit(l, newApp()) }

// do sends a request and returns the recorder.
func do(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	var body io.Reader
	if method == "POST" {
		body = strings.NewReader(`{"Name":"x"}`)
	}
	r := httptest.NewRequest(method, path, body)
	r.RemoteAddr = "10.0.0.1:1234"
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func key(k string) map[string]string { return map[string]string{"X-API-Key": k} }

func exhaust(t *testing.T, h http.Handler, hdr map[string]string) {
	t.Helper()
	for i := 0; i < burst; i++ {
		if w := do(h, "GET", "/items", hdr); w.Code != 200 {
			t.Fatalf("request %d: got %d", i+1, w.Code)
		}
	}
}

// 1
func TestBurst(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	exhaust(t, h, key("a"))
	if w := do(h, "GET", "/items", key("a")); w.Code != 429 {
		t.Fatalf("21st: got %d want 429", w.Code)
	}
	if burst != 20 {
		t.Fatalf("burst constant = %d", burst)
	}
}

// 2
func TestRefill(t *testing.T) {
	c := newFakeClock()
	h := testHandler(newTestLimiter(c))
	exhaust(t, h, key("a"))
	c.advance(600 * time.Millisecond)
	if w := do(h, "GET", "/items", key("a")); w.Code != 200 {
		t.Fatalf("after 0.6s: got %d want 200", w.Code)
	}
	if w := do(h, "GET", "/items", key("a")); w.Code != 429 {
		t.Fatalf("second after 0.6s: got %d want 429", w.Code)
	}
	if ratePerMinute != 100 {
		t.Fatalf("rate constant = %d", ratePerMinute)
	}
}

// 3
func TestRetryAfter(t *testing.T) {
	c := newFakeClock()
	h := testHandler(newTestLimiter(c))
	exhaust(t, h, key("a"))
	w := do(h, "GET", "/items", key("a"))
	if w.Code != 429 {
		t.Fatalf("got %d", w.Code)
	}
	ra := w.Header().Get("Retry-After")
	n, err := strconv.Atoi(ra)
	if err != nil || n < 1 {
		t.Fatalf("Retry-After %q not integer >= 1", ra)
	}
	if n != 1 { // next token in 0.6s, rounded up
		t.Fatalf("Retry-After = %d want 1", n)
	}
	if w.Body.String() != "rate limit exceeded" {
		t.Fatalf("body %q", w.Body.String())
	}
	// Honouring it works.
	c.advance(time.Duration(n) * time.Second)
	if w := do(h, "GET", "/items", key("a")); w.Code != 200 {
		t.Fatalf("after Retry-After: %d", w.Code)
	}
}

func TestRetryAfterMatchesNextToken(t *testing.T) {
	c := newFakeClock()
	l := newLimiter(1, 1, idleTTL, maxKeys, c.now, (&logCounter{}).logf) // 1 token / minute
	if ok, _ := l.allow("k"); !ok {
		t.Fatal("first should pass")
	}
	ok, ra := l.allow("k")
	if ok || ra != time.Minute {
		t.Fatalf("ok=%v ra=%v want false, 1m", ok, ra)
	}
	c.advance(45 * time.Second)
	if _, ra = l.allow("k"); ra != 15*time.Second {
		t.Fatalf("ra=%v want 15s", ra)
	}
}

// 4
func TestIsolation(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	exhaust(t, h, key("a"))
	if w := do(h, "GET", "/items", key("a")); w.Code != 429 {
		t.Fatal("a should be limited")
	}
	if w := do(h, "GET", "/items", key("b")); w.Code != 200 {
		t.Fatalf("b affected: %d", w.Code)
	}
}

// 5
func TestHealthzNeverThrottled(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	exhaust(t, h, key("a"))
	for i := 0; i < 1000; i++ {
		if w := do(h, "GET", "/healthz", key("a")); w.Code != 200 {
			t.Fatalf("healthz %d: %d", i, w.Code)
		}
	}
	// And healthz did not consume budget for others either.
	if w := do(h, "GET", "/items", key("a")); w.Code != 429 {
		t.Fatal("a should still be limited")
	}
}

// 6
func TestSharedBudget(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		m := "GET"
		if i%2 == 1 {
			m = "POST"
		}
		if w := do(h, m, "/items", key("a")); w.Code >= 400 {
			t.Fatalf("%s %d: %d", m, i, w.Code)
		}
	}
	if w := do(h, "GET", "/items", key("a")); w.Code != 429 {
		t.Fatalf("GET after mixed burst: %d", w.Code)
	}
	if w := do(h, "POST", "/items", key("a")); w.Code != 429 {
		t.Fatalf("POST after mixed burst: %d", w.Code)
	}
}

// 7
func TestSameKeyDifferentIPs(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", map[string]string{"X-API-Key": "k", "X-Forwarded-For": fmt.Sprintf("1.1.1.%d", i)})
	}
	w := do(h, "GET", "/items", map[string]string{"X-API-Key": "k", "X-Forwarded-For": "8.8.8.8"})
	if w.Code != 429 {
		t.Fatalf("got %d want 429", w.Code)
	}
}

// 8
func TestNoKeyDifferentXFF(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	a := map[string]string{"X-Forwarded-For": "1.1.1.1"}
	b := map[string]string{"X-Forwarded-For": "2.2.2.2"}
	exhaust(t, h, a)
	if w := do(h, "GET", "/items", a); w.Code != 429 {
		t.Fatal("a should be limited")
	}
	if w := do(h, "GET", "/items", b); w.Code != 200 {
		t.Fatalf("b: %d", w.Code)
	}
}

// 9
func TestSpoofedXFFUsesLastEntry(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", map[string]string{"X-Forwarded-For": fmt.Sprintf("1.2.3.%d, 9.9.9.9", i)})
	}
	w := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "7.7.7.7, 9.9.9.9"})
	if w.Code != 429 {
		t.Fatalf("rotating first entry got fresh bucket: %d", w.Code)
	}
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-Forwarded-For", " 1.2.3.4 ,  9.9.9.9 ")
	if got := callerKey(r); got != "ip:9.9.9.9" {
		t.Fatalf("callerKey = %q", got)
	}
}

// 10
func TestEmptyKeyTreatedAsNoKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-API-Key", "")
	r.Header.Set("X-Forwarded-For", "5.5.5.5")
	if got := callerKey(r); got != "ip:5.5.5.5" {
		t.Fatalf("callerKey = %q", got)
	}
	h := testHandler(newTestLimiter(newFakeClock()))
	exhaust(t, h, map[string]string{"X-API-Key": "", "X-Forwarded-For": "5.5.5.5"})
	if w := do(h, "GET", "/items", map[string]string{"X-API-Key": "", "X-Forwarded-For": "6.6.6.6"}); w.Code != 200 {
		t.Fatalf("empty key callers share a bucket: %d", w.Code)
	}
}

// 11
func TestKeyAndIPNamespaces(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	exhaust(t, h, key("1.2.3.4"))
	if w := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "1.2.3.4"}); w.Code != 200 {
		t.Fatalf("IP shared bucket with key: %d", w.Code)
	}
}

// 12
func TestFallbacks(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = "10.1.2.3:5555"
	if got := callerKey(r); got != "ip:10.1.2.3" {
		t.Fatalf("no XFF: %q", got)
	}
	for _, v := range []string{",", " , ", "not an ip", "1.2.3.4,", "[::1", "\x00"} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = "10.1.2.3:5555"
		r.Header.Set("X-Forwarded-For", v)
		got := callerKey(r) // must not panic
		if got == "ip:" || got == "key:" || got == "" {
			t.Fatalf("XFF %q produced shared empty key %q", v, got)
		}
	}
	// "1.2.3.4," has an empty last entry: fall back to RemoteAddr.
	r.Header.Set("X-Forwarded-For", "1.2.3.4,")
	if got := callerKey(r); got != "ip:10.1.2.3" {
		t.Fatalf("empty last entry: %q", got)
	}
	// RemoteAddr without a port.
	r2 := httptest.NewRequest("GET", "/items", nil)
	r2.RemoteAddr = "10.9.9.9"
	if got := callerKey(r2); got != "ip:10.9.9.9" {
		t.Fatalf("no-port RemoteAddr: %q", got)
	}
}

// 13
func TestEviction(t *testing.T) {
	c := newFakeClock()
	l := newTestLimiter(c)
	for i := 0; i < 50; i++ {
		l.allow(fmt.Sprintf("k%d", i))
	}
	if n := l.size(); n != 50 {
		t.Fatalf("size %d", n)
	}
	c.advance(idleTTL + 2*time.Minute)
	l.allow("trigger")
	if n := l.size(); n != 1 {
		t.Fatalf("size after TTL = %d want 1", n)
	}
}

func TestEvictionKeepsActive(t *testing.T) {
	c := newFakeClock()
	l := newTestLimiter(c)
	l.allow("idle")
	for i := 0; i < 12; i++ {
		c.advance(time.Minute)
		l.allow("busy")
	}
	if n := l.size(); n != 1 {
		t.Fatalf("size = %d want 1 (only busy)", n)
	}
}

// 14
func TestCap(t *testing.T) {
	c := newFakeClock()
	lc := &logCounter{}
	const capN = 10
	l := newLimiter(ratePerMinute, burst, idleTTL, capN, c.now, lc.logf)
	for i := 0; i < capN; i++ {
		l.allow(fmt.Sprintf("real%d", i))
	}
	// Past the cap: all share one overflow bucket.
	pass := 0
	for i := 0; i < 5*burst; i++ {
		if ok, _ := l.allow(fmt.Sprintf("junk%d", i)); ok {
			pass++
		}
	}
	if pass != burst {
		t.Fatalf("overflow passed %d want %d", pass, burst)
	}
	if n := l.size(); n > capN {
		t.Fatalf("size %d exceeds cap %d", n, capN)
	}
	if got := lc.n.Load(); got != 1 {
		t.Fatalf("cap log lines = %d want 1", got)
	}
	// Existing keys keep their own buckets.
	if ok, _ := l.allow("real0"); !ok {
		t.Fatal("existing key throttled by overflow")
	}
	if got := lc.n.Load(); got != 1 {
		t.Fatalf("cap log lines = %d want 1", got)
	}
}

func TestCapSweepsBeforeOverflow(t *testing.T) {
	c := newFakeClock()
	lc := &logCounter{}
	l := newLimiter(ratePerMinute, burst, idleTTL, 5, c.now, lc.logf)
	for i := 0; i < 5; i++ {
		l.allow(fmt.Sprintf("old%d", i))
	}
	c.advance(idleTTL + time.Second)
	for i := 0; i < burst+1; i++ {
		if ok, _ := l.allow("new"); !ok && i < burst {
			t.Fatal("new key throttled although idle buckets were evictable")
		}
	}
	if lc.n.Load() != 0 {
		t.Fatal("cap log fired although sweep freed space")
	}
}

// 15
func TestConcurrentOneKey(t *testing.T) {
	c := newFakeClock()
	l := newTestLimiter(c)
	var ok atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if a, _ := l.allow("same"); a {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != burst {
		t.Fatalf("passed %d want %d", ok.Load(), burst)
	}
}

func TestConcurrentManyKeys(t *testing.T) {
	c := newFakeClock()
	l := newLimiter(ratePerMinute, burst, idleTTL, 50, c.now, (&logCounter{}).logf)
	h := limit(l, newApp())
	var wg sync.WaitGroup
	for g := 0; g < 32; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				do(h, "GET", "/items", key(fmt.Sprintf("k%d", (g*7+i)%80)))
				if i%50 == 0 {
					c.advance(time.Minute)
				}
			}
		}(g)
	}
	wg.Wait()
}

// 16
func TestExistingBehaviour(t *testing.T) {
	h := testHandler(newTestLimiter(newFakeClock()))
	w := do(h, "GET", "/healthz", nil)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %q", w.Code, w.Body.String())
	}
	w = do(h, "POST", "/items", key("a"))
	if w.Code != 201 || strings.TrimSpace(w.Body.String()) != `{"id":1,"name":"x"}` {
		t.Fatalf("post: %d %q", w.Code, w.Body.String())
	}
	w = do(h, "GET", "/items", key("a"))
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `[{"id":1,"name":"x"}]` {
		t.Fatalf("get: %d %q", w.Code, w.Body.String())
	}
	r := httptest.NewRequest("POST", "/items", strings.NewReader(`{}`))
	r.Header.Set("X-API-Key", "a")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != 400 || rec.Body.String() != "name is required\n" {
		t.Fatalf("bad post: %d %q", rec.Code, rec.Body.String())
	}
	// No extra rate-limit headers on success.
	if v := w.Header().Get("Retry-After"); v != "" {
		t.Fatalf("unexpected Retry-After on 200: %q", v)
	}
}

func TestNewServerWired(t *testing.T) {
	h := newServer()
	for i := 0; i < burst; i++ {
		do(h, "GET", "/items", key("wired"))
	}
	if w := do(h, "GET", "/items", key("wired")); w.Code != 429 {
		t.Fatalf("newServer not limited: %d", w.Code)
	}
}
