package main

import (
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

// testHandler wraps a trivial handler with the limiter.
func testHandler(l *limiter) http.Handler {
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }
	mux.HandleFunc("/healthz", ok)
	mux.HandleFunc("/items", ok)
	return limit(l, mux)
}

func do(h http.Handler, method, path string, hdr map[string]string, remote string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if remote != "" {
		r.RemoteAddr = remote
	}
	for k, v := range hdr {
		r.Header[http.CanonicalHeaderKey(k)] = []string{v}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func keyHdr(k string) map[string]string { return map[string]string{"X-API-Key": k} }

func exhaust(t *testing.T, h http.Handler, hdr map[string]string) {
	t.Helper()
	for i := 0; i < burst; i++ {
		if w := do(h, "GET", "/items", hdr, ""); w.Code != 200 {
			t.Fatalf("request %d: got %d", i, w.Code)
		}
	}
}

// 1
func TestBurst(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("a"))
	if w := do(h, "GET", "/items", keyHdr("a"), ""); w.Code != 429 {
		t.Fatalf("21st: got %d", w.Code)
	}
}

// 2
func TestRefill(t *testing.T) {
	c := newFakeClock()
	h := testHandler(testLimiter(c))
	exhaust(t, h, keyHdr("a"))
	c.advance(600 * time.Millisecond)
	if w := do(h, "GET", "/items", keyHdr("a"), ""); w.Code != 200 {
		t.Fatalf("after 0.6s: got %d", w.Code)
	}
	if w := do(h, "GET", "/items", keyHdr("a"), ""); w.Code != 429 {
		t.Fatalf("second after 0.6s: got %d", w.Code)
	}
}

// 3
func TestRetryAfter(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	h := testHandler(l)
	exhaust(t, h, keyHdr("a"))
	w := do(h, "GET", "/items", keyHdr("a"), "")
	if w.Code != 429 {
		t.Fatalf("got %d", w.Code)
	}
	n, err := strconv.Atoi(w.Header().Get("Retry-After"))
	if err != nil || n < 1 {
		t.Fatalf("bad Retry-After %q", w.Header().Get("Retry-After"))
	}
	if n != 1 {
		t.Fatalf("0.6s wait should round up to 1, got %d", n)
	}
	if strings.TrimSpace(w.Body.String()) != "rate limit exceeded" {
		t.Fatalf("body %q", w.Body.String())
	}
	if _, retry := l.allow("key:a"); retry != 600*time.Millisecond {
		t.Fatalf("retryAfter = %v, want 600ms", retry)
	}
	c.advance(300 * time.Millisecond)
	if _, retry := l.allow("key:a"); retry != 300*time.Millisecond {
		t.Fatalf("retryAfter = %v, want 300ms", retry)
	}
}

// 4
func TestIsolation(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("a"))
	if w := do(h, "GET", "/items", keyHdr("b"), ""); w.Code != 200 {
		t.Fatalf("B affected: %d", w.Code)
	}
}

// 5
func TestHealthzExempt(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("a"))
	if w := do(h, "GET", "/items", keyHdr("a"), ""); w.Code != 429 {
		t.Fatalf("expected exhausted, got %d", w.Code)
	}
	for i := 0; i < 1000; i++ {
		if w := do(h, "GET", "/healthz", keyHdr("a"), ""); w.Code != 200 {
			t.Fatalf("healthz %d: %d", i, w.Code)
		}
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
		if w := do(h, m, "/items", keyHdr("a"), ""); w.Code != 200 {
			t.Fatalf("%d: %d", i, w.Code)
		}
	}
	if w := do(h, "POST", "/items", keyHdr("a"), ""); w.Code != 429 {
		t.Fatalf("POST not sharing: %d", w.Code)
	}
	if w := do(h, "GET", "/items", keyHdr("a"), ""); w.Code != 429 {
		t.Fatalf("GET not sharing: %d", w.Code)
	}
}

// 7
func TestSameKeyDifferentIPs(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		hdr := keyHdr("a")
		hdr["X-Forwarded-For"] = "10.0.0." + strconv.Itoa(i+1)
		if w := do(h, "GET", "/items", hdr, ""); w.Code != 200 {
			t.Fatalf("%d: %d", i, w.Code)
		}
	}
	hdr := keyHdr("a")
	hdr["X-Forwarded-For"] = "10.0.1.1"
	if w := do(h, "GET", "/items", hdr, ""); w.Code != 429 {
		t.Fatalf("got %d", w.Code)
	}
}

// 8
func TestNoKeySeparateIPs(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	a := map[string]string{"X-Forwarded-For": "1.1.1.1"}
	exhaust(t, h, a)
	if w := do(h, "GET", "/items", a, ""); w.Code != 429 {
		t.Fatalf("got %d", w.Code)
	}
	if w := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "2.2.2.2"}, ""); w.Code != 200 {
		t.Fatalf("other IP throttled: %d", w.Code)
	}
}

// 9
func TestSpoofedXFF(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 9.9.9.9")
	if got := callerKey(r); got != "ip:9.9.9.9" {
		t.Fatalf("got %q", got)
	}
	h := testHandler(testLimiter(newFakeClock()))
	for i := 0; i < burst; i++ {
		hdr := map[string]string{"X-Forwarded-For": "10.0.0." + strconv.Itoa(i+1) + ", 9.9.9.9"}
		if w := do(h, "GET", "/items", hdr, ""); w.Code != 200 {
			t.Fatalf("%d: %d", i, w.Code)
		}
	}
	hdr := map[string]string{"X-Forwarded-For": "10.9.9.9, 9.9.9.9"}
	if w := do(h, "GET", "/items", hdr, ""); w.Code != 429 {
		t.Fatalf("rotating first entry gave fresh bucket: %d", w.Code)
	}
}

// 10
func TestEmptyKeyIsNoKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header["X-Api-Key"] = []string{""}
	r.Header.Set("X-Forwarded-For", "5.5.5.5")
	if got := callerKey(r); got != "ip:5.5.5.5" {
		t.Fatalf("got %q", got)
	}
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, map[string]string{"X-API-Key": "", "X-Forwarded-For": "5.5.5.5"})
	if w := do(h, "GET", "/items", map[string]string{"X-API-Key": "", "X-Forwarded-For": "6.6.6.6"}, ""); w.Code != 200 {
		t.Fatalf("empty keys share a bucket: %d", w.Code)
	}
}

// 11
func TestKeyAndIPNamespaces(t *testing.T) {
	h := testHandler(testLimiter(newFakeClock()))
	exhaust(t, h, keyHdr("1.2.3.4"))
	if w := do(h, "GET", "/items", map[string]string{"X-Forwarded-For": "1.2.3.4"}, ""); w.Code != 200 {
		t.Fatalf("key collided with IP: %d", w.Code)
	}
}

// 12
func TestFallbacks(t *testing.T) {
	r := httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = "7.7.7.7:5555"
	if got := callerKey(r); got != "ip:7.7.7.7" {
		t.Fatalf("got %q", got)
	}
	for _, v := range []string{"garbage", ",", " , ", "1.2.3.4,", "\x00", "[::"} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.RemoteAddr = "7.7.7.7:5555"
		r.Header.Set("X-Forwarded-For", v)
		got := callerKey(r)
		if got == "" || got == "ip:" || got == "key:" {
			t.Fatalf("XFF %q gave empty key %q", v, got)
		}
	}
	r = httptest.NewRequest("GET", "/items", nil)
	r.RemoteAddr = "7.7.7.7:5555"
	r.Header.Set("X-Forwarded-For", "garbage")
	if got := callerKey(r); got != "ip:7.7.7.7" {
		t.Fatalf("malformed should fall back to RemoteAddr, got %q", got)
	}
	r.RemoteAddr = ""
	if got := callerKey(r); got == "ip:" || got == "" {
		t.Fatalf("empty RemoteAddr gave %q", got)
	}
}

// 13
func TestEviction(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	for i := 0; i < 50; i++ {
		l.allow("key:" + strconv.Itoa(i))
	}
	if l.size() != 50 {
		t.Fatalf("size %d", l.size())
	}
	c.advance(idleTTL + 2*time.Minute)
	l.allow("key:fresh")
	if got := l.size(); got != 1 {
		t.Fatalf("size after TTL = %d, want 1", got)
	}
}

// 14
func TestCap(t *testing.T) {
	c := newFakeClock()
	var logs int32
	l := newLimiter(ratePerMinute, 3, idleTTL, 5, c.now, func(string, ...any) { atomic.AddInt32(&logs, 1) })
	for i := 0; i < 5; i++ {
		l.allow("key:existing" + strconv.Itoa(i))
	}
	// New keys past the cap share one overflow bucket (burst 3).
	okCount := 0
	for i := 0; i < 50; i++ {
		if ok, _ := l.allow("key:new" + strconv.Itoa(i)); ok {
			okCount++
		}
	}
	if okCount != 3 {
		t.Fatalf("overflow admitted %d, want 3", okCount)
	}
	if l.size() > 5 {
		t.Fatalf("size %d exceeds cap", l.size())
	}
	// Existing keys keep their own buckets.
	if ok, _ := l.allow("key:existing0"); !ok {
		t.Fatal("existing key throttled by overflow")
	}
	if n := atomic.LoadInt32(&logs); n != 1 {
		t.Fatalf("log lines = %d, want 1", n)
	}
}

// 15
func TestConcurrentOneKey(t *testing.T) {
	l := testLimiter(newFakeClock())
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
		t.Fatalf("admitted %d, want %d", ok, burst)
	}
}

func TestConcurrentManyKeys(t *testing.T) {
	c := newFakeClock()
	l := testLimiter(c)
	h := testHandler(l)
	var wg sync.WaitGroup
	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				do(h, "GET", "/items", keyHdr("k"+strconv.Itoa((g*7+i)%40)), "")
				if i%25 == 0 {
					c.advance(time.Minute)
				}
			}
		}(g)
	}
	wg.Wait()
}

// 16
func TestExistingBehavior(t *testing.T) {
	h := newServer()
	r := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %q", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("POST", "/items", strings.NewReader(`{"Name":"pen"}`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 201 || strings.TrimSpace(w.Body.String()) != `{"id":1,"name":"pen"}` {
		t.Fatalf("post: %d %q", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("POST", "/items", strings.NewReader(`{}`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 || strings.TrimSpace(w.Body.String()) != "name is required" {
		t.Fatalf("bad post: %d %q", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("GET", "/items", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `[{"id":1,"name":"pen"}]` {
		t.Fatalf("get: %d %q", w.Code, w.Body.String())
	}
}
