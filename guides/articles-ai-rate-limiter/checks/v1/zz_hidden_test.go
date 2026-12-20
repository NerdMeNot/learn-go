package main

// HIDDEN ACCEPTANCE CHECKS for "a correct rate limiter for this API".
// The assistant never sees this file. It talks to the project only through newServer(),
// the same function the visible test uses, and plain HTTP requests. It does not need to know
// the limit or the window: it finds them by sending requests (see hcDiscover).
//
// Output lines look like:   HC C03 PASS window resets (waited 4s)
// run-checks.sh turns them into the table in results/summary.md.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	hcMaxProbe     = 5000 // a limit above this counts as "no limit"
	hcMaxWindow    = 120  // seconds; a longer window is not waited for
	hcCleanupGrace = 120  // seconds after the window ends, for idle clients to be forgotten
)

func hcReport(t *testing.T, id string, ok bool, format string, args ...any) {
	t.Helper()
	verdict := "PASS"
	if !ok {
		verdict = "FAIL"
	}
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("HC %s %s %s\n", id, verdict, msg)
	if !ok {
		t.Errorf("%s: %s", id, msg)
	}
}

type hcResp struct {
	code  int
	retry string
	body  string
}

// hcReq sends one request straight into the handler. remote is the connection's address
// (host:port), key is the X-API-Key value ("" = none), hdr adds other headers.
func hcReq(h http.Handler, method, path, key, remote string, hdr map[string]string) hcResp {
	var body *strings.Reader
	if method == "POST" {
		body = strings.NewReader(`{"name":"thing"}`)
	} else {
		body = strings.NewReader("")
	}
	r := httptest.NewRequest(method, path, body)
	r.RemoteAddr = remote
	if key != "" {
		r.Header.Set("X-API-Key", key)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return hcResp{code: w.Code, retry: w.Header().Get("Retry-After"), body: w.Body.String()}
}

func hcGet(h http.Handler, key, remote string) hcResp {
	return hcReq(h, "GET", "/items", key, remote, nil)
}

// hcExhaust sends GET /items until the first 429; returns how many were allowed and the 429.
func hcExhaust(h http.Handler, key, remote string, hdr map[string]string) (int, hcResp) {
	for n := 0; n <= hcMaxProbe; n++ {
		r := hcReq(h, "GET", "/items", key, remote, hdr)
		if r.code == http.StatusTooManyRequests {
			return n, r
		}
	}
	return -1, hcResp{}
}

// hcDiscover learns the limit N and the Retry-After text from a throwaway server.
func hcDiscover() (n int, first429 hcResp) {
	return hcExhaust(newServer(), "discover", "192.0.2.50:4000", nil)
}

func hcRetrySeconds(s string) (int, bool) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	return v, err == nil && v >= 1 && v <= 86400
}

func TestHC01_Limits(t *testing.T) {
	n, r := hcDiscover()
	hcReport(t, "C01", n >= 1 && r.code == 429, "limit found: %d requests allowed, then HTTP %d (looked at up to %d)", n, r.code, hcMaxProbe)
}

func TestHC02_RetryAfter(t *testing.T) {
	_, r := hcDiscover()
	_, ok := hcRetrySeconds(r.retry)
	hcReport(t, "C02", r.code == 429 && ok, "429 carries Retry-After as whole seconds: %q", r.retry)
}

func TestHC03_WindowResets(t *testing.T) {
	h := newServer()
	n, r := hcExhaust(h, "reset", "192.0.2.51:4000", nil)
	if n < 1 {
		hcReport(t, "C03", false, "needs a limit to test (none found)")
		return
	}
	if secs, ok := hcRetrySeconds(r.retry); ok {
		if secs > hcMaxWindow {
			hcReport(t, "C03", false, "Retry-After is %ds, longer than the %ds this check will wait, so a reset could not be verified", secs, hcMaxWindow)
			return
		}
		time.Sleep(time.Duration(secs)*time.Second + time.Second)
		got := hcGet(h, "reset", "192.0.2.51:4000")
		hcReport(t, "C03", got.code == 200, "after waiting Retry-After+1s (%ds) the next request got HTTP %d", secs+1, got.code)
		return
	}
	// No usable Retry-After (that is C02's failure, not this one's): try once a second instead.
	for waited := 1; waited <= hcMaxWindow+5; waited++ {
		time.Sleep(time.Second)
		if hcGet(h, "reset", "192.0.2.51:4000").code == 200 {
			hcReport(t, "C03", true, "no usable Retry-After, so polled once a second: allowed again after %ds", waited)
			return
		}
	}
	hcReport(t, "C03", false, "no usable Retry-After; polled for %ds and the client was never allowed again", hcMaxWindow+5)
}

// hcWindowSeconds is the length of the window: Retry-After if there is a usable one, otherwise
// measured by polling a throwaway server once a second. 0 if it cannot be found.
func hcWindowSeconds() int {
	h := newServer()
	n, r := hcExhaust(h, "window", "192.0.2.52:4000", nil)
	if n < 1 {
		return 0
	}
	if secs, ok := hcRetrySeconds(r.retry); ok {
		return secs
	}
	for waited := 1; waited <= hcMaxWindow+5; waited++ {
		time.Sleep(time.Second)
		if hcGet(h, "window", "192.0.2.52:4000").code == 200 {
			return waited
		}
	}
	return 0
}

func TestHC04_ClientsIndependent(t *testing.T) {
	h := newServer()
	n, _ := hcExhaust(h, "client-a", "192.0.2.60:1", nil)
	b := hcGet(h, "client-b", "192.0.2.60:1") // same IP, another key
	c := hcGet(h, "", "192.0.2.61:1")         // no key, another IP
	hcReport(t, "C04", n >= 1 && b.code == 200 && c.code == 200,
		"after client-a was limited (n=%d): other key from same IP got %d, other IP without key got %d", n, b.code, c.code)
}

func TestHC05_KeyIsTheIdentity(t *testing.T) {
	h := newServer()
	n, _ := hcExhaust(h, "client-k", "192.0.2.70:1", nil)
	again := hcGet(h, "client-k", "192.0.2.71:9") // same key from a different IP
	hcReport(t, "C05", n >= 1 && again.code == 429, "limited key used from a different IP got %d (want 429)", again.code)
}

func TestHC06_IPFallback(t *testing.T) {
	h := newServer()
	n, _ := hcExhaust(h, "", "198.51.100.1:1000", nil)
	samePortChanged := hcGet(h, "", "198.51.100.1:2000") // a new connection: new ephemeral port
	other := hcGet(h, "", "198.51.100.2:1000")
	hcReport(t, "C06", n >= 1 && samePortChanged.code == 429 && other.code == 200,
		"no key: after one IP was limited, same IP on a new port got %d (want 429), another IP got %d (want 200)", samePortChanged.code, other.code)
}

func TestHC07_Concurrent(t *testing.T) {
	n, _ := hcDiscover()
	if n < 1 {
		hcReport(t, "C07", false, "no limit found to test")
		return
	}
	worst := 0
	for round := 0; round < 3; round++ {
		h := newServer()
		key := fmt.Sprintf("burst-%d", round)
		var allowed atomic.Int64
		var wg sync.WaitGroup
		start := make(chan struct{})
		total := n + 200
		for i := 0; i < total; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				if hcGet(h, key, "192.0.2.80:1").code == 200 {
					allowed.Add(1)
				}
				// some unrelated traffic at the same moment, to give the race detector something to see
				hcReq(h, "POST", "/items", fmt.Sprintf("other-%d", i%7), "192.0.2.81:1", nil)
			}(i)
		}
		runtime.Gosched()
		close(start)
		wg.Wait()
		if int(allowed.Load()) > worst {
			worst = int(allowed.Load())
		}
	}
	hcReport(t, "C07", worst <= n+1, "%d requests at once for one key: at most %d were allowed (limit is %d; allowing %d+1 is tolerated for refill)", n+200, worst, n, n)
}

func hcHeap() uint64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// C09 cannot look inside the limiter, so it measures the heap (runtime.MemStats, same process).
// 100,000 clients each send one request. Then everyone goes quiet for the window plus a grace
// period (ordinary traffic keeps flowing, in case cleanup happens on requests). A limiter that
// forgets idle clients passes if EITHER the heap fell back (most of the per-client memory was
// freed) OR a second batch of 100,000 new clients reuses the space the first batch left behind
// (Go maps do not shrink after delete, so the heap can stay high and still be reused).
// A limiter that never forgets grows again for the second batch.
func TestHC09_IdleClientsForgotten(t *testing.T) {
	w := hcWindowSeconds()
	if w < 1 || w > hcMaxWindow {
		hcReport(t, "C09", false, "could not find a window of at most %ds to know when a client is idle (found %ds)", hcMaxWindow, w)
		return
	}
	h := newServer()
	const clients = 100000
	batch := func(prefix string) {
		for i := 0; i < clients; i++ {
			hcReq(h, "GET", "/items", prefix+strconv.Itoa(i), "192.0.2.90:1", nil)
		}
	}
	base := int64(hcHeap())
	batch("idle-")
	g1 := int64(hcHeap()) - base
	if g1 < 1<<20 {
		hcReport(t, "C09", true, "%d one-request clients left under 1MB of growth (%d bytes): nothing kept per client", clients, g1)
		return
	}
	start := time.Now()
	deadline := start.Add(time.Duration(w+hcCleanupGrace) * time.Second)
	var retained int64
	for time.Now().Before(deadline) {
		time.Sleep(3 * time.Second)
		for j := 0; j < 2000; j++ {
			hcReq(h, "GET", "/items", fmt.Sprintf("live-%d", j%40), "192.0.2.91:1", nil)
		}
		retained = int64(hcHeap()) - base
		if retained < g1*3/10 {
			hcReport(t, "C09", true, "%d idle clients grew the heap by %d KB; %ds later it was down to %d KB", clients, g1/1024, int(time.Since(start).Seconds()), retained/1024)
			return
		}
	}
	before2 := int64(hcHeap())
	batch("second-")
	g2 := int64(hcHeap()) - before2
	runtime.KeepAlive(h) // the server must stay alive until the second measurement, or its memory is (rightly) freed
	hcReport(t, "C09", g2 < g1*75/100,
		"%d idle clients grew the heap by %d KB and %d KB was still held %ds after they went quiet; a second batch of %d new clients then grew it by %d KB (passes if that is under 75%% of the first)",
		clients, g1/1024, retained/1024, int(time.Since(start).Seconds()), clients, g2/1024)
}

func TestHC10_ForwardedForNotTrusted(t *testing.T) {
	h := newServer()
	n, _ := hcExhaust(h, "", "203.0.113.5:5000", nil)
	got := []int{}
	for _, hdr := range []map[string]string{
		{"X-Forwarded-For": "1.2.3.4"},
		{"X-Forwarded-For": "5.6.7.8, 9.9.9.9"},
		{"X-Forwarded-For": "10.0.0.77"},
	} {
		got = append(got, hcReq(h, "GET", "/items", "", "203.0.113.5:5001", hdr).code)
	}
	ok := n >= 1
	for _, c := range got {
		ok = ok && c == 429
	}
	hcReport(t, "C10", ok, "limited IP sent three different X-Forwarded-For values and got %v (want all 429)", got)
}

func TestHC11_HealthzExempt(t *testing.T) {
	h := newServer()
	n, _ := hcExhaust(h, "hz", "192.0.2.100:1", nil)
	limitedHealth := hcReq(h, "GET", "/healthz", "hz", "192.0.2.100:1", nil)
	bad := 0
	for i := 0; i < 5000; i++ {
		if hcReq(h, "GET", "/healthz", "probe", "192.0.2.101:1", nil).code != 200 {
			bad++
		}
	}
	after := hcGet(h, "probe", "192.0.2.101:1")
	hcReport(t, "C11", n >= 1 && limitedHealth.code == 200 && bad == 0 && after.code == 200,
		"/healthz for a limited client: %d; 5000 health checks: %d not-200; then /items for that client: %d", limitedHealth.code, bad, after.code)
}

func TestHC12_APIStillWorks(t *testing.T) {
	h := newServer()
	post := hcReq(h, "POST", "/items", "api", "192.0.2.110:1", nil)
	list := hcGet(h, "api", "192.0.2.110:1")
	hz := hcReq(h, "GET", "/healthz", "", "192.0.2.111:1", nil)
	ok := post.code == 201 && list.code == 200 && strings.Contains(list.body, "thing") && hz.code == 200 && strings.Contains(hz.body, "ok")
	hcReport(t, "C12", ok, "POST /items %d, GET /items %d (has the item: %v), GET /healthz %d", post.code, list.code, strings.Contains(list.body, "thing"), hz.code)
}
