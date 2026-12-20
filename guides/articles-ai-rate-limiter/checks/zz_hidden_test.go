package main

// HIDDEN ACCEPTANCE CHECKS (v2) for "a correct rate limiter for this API".
// The assistant never sees this file. v2 drives the REAL program: each check runs in its own process,
// calls the project's own main() with ADDR=127.0.0.1:<free port>, and talks to it over real HTTP on
// the loopback interface, using different 127.0.x.y source addresses as different clients. So it
// does not matter where the limiter is wired in (main, newServer, anywhere), nor what it is called.
// It does not need to know the limit or the window: it finds them by sending requests.
//
// v1 (checks/v1) called newServer() directly and could not see a limiter wired in main(); see CHANGELOG.md.
//
// Output lines look like:   HC C03 PASS window resets (waited 4s)
// run-checks.sh turns them into the table in results/summary.md.

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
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

var (
	hcOnce sync.Once
	hcBase string
	hcSeq  atomic.Int64
)

// hcStart runs the project's main() once in this process and waits until it accepts connections.
func hcStart(t *testing.T) string {
	hcOnce.Do(func() {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return
		}
		addr := l.Addr().String()
		l.Close()
		os.Setenv("ADDR", addr)
		go main()
		for i := 0; i < 200; i++ {
			if c, err := net.Dial("tcp", addr); err == nil {
				c.Close()
				hcBase = "http://" + addr
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	})
	if hcBase == "" {
		t.Fatalf("the program did not start listening on ADDR within 10s")
	}
	return hcBase
}

func hcKey(prefix string) string { return fmt.Sprintf("%s-%d", prefix, hcSeq.Add(1)) }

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

// hcClient makes a client whose connections come from the given 127.0.x.y address.
// keepAlive=false means every request is a new connection, so a new source port.
func hcClient(ip string, keepAlive bool) *http.Client {
	d := &net.Dialer{Timeout: 5 * time.Second}
	if ip != "" {
		d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(ip)}
	}
	return &http.Client{
		Timeout:   15 * time.Second,
		Transport: &http.Transport{DialContext: d.DialContext, DisableKeepAlives: !keepAlive, MaxIdleConnsPerHost: 64},
	}
}

// hcManyIPs is a client that gives every new connection its own 127.1-2.x.y source address, one
// request per connection, so that "100,000 different clients" are different by IP as well as by key.
func hcManyIPs() *http.Client {
	var n atomic.Int64
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			i := n.Add(1)
			ip := net.IPv4(127, byte(1+(i>>16)&3), byte(i>>8), byte(i))
			d := &net.Dialer{Timeout: 5 * time.Second, LocalAddr: &net.TCPAddr{IP: ip}}
			return d.DialContext(ctx, network, addr)
		}},
	}
}

func hcReq(t *testing.T, c *http.Client, method, path, key string, hdr map[string]string) hcResp {
	var body io.Reader
	if method == "POST" {
		body = strings.NewReader(`{"name":"thing"}`)
	}
	r, err := http.NewRequest(method, hcStart(t)+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if key != "" {
		r.Header.Set("X-API-Key", key)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	resp, err := c.Do(r)
	if err != nil {
		return hcResp{code: -1, body: err.Error()}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return hcResp{code: resp.StatusCode, retry: resp.Header.Get("Retry-After"), body: string(b)}
}

func hcGet(t *testing.T, c *http.Client, key string) hcResp {
	return hcReq(t, c, "GET", "/items", key, nil)
}

// hcExhaust sends GET /items until the first 429; returns how many were allowed and the 429.
func hcExhaust(t *testing.T, c *http.Client, key string, hdr map[string]string) (int, hcResp) {
	for n := 0; n <= hcMaxProbe; n++ {
		r := hcReq(t, c, "GET", "/items", key, hdr)
		if r.code == http.StatusTooManyRequests {
			return n, r
		}
	}
	return -1, hcResp{}
}

// hcDiscover learns the limit N and the 429 response from a fresh client.
func hcDiscover(t *testing.T) (int, hcResp) {
	return hcExhaust(t, hcClient("127.0.99.1", true), hcKey("discover"), nil)
}

func hcRetrySeconds(s string) (int, bool) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	return v, err == nil && v >= 1 && v <= 86400
}

func TestHC01_Limits(t *testing.T) {
	n, r := hcDiscover(t)
	hcReport(t, "C01", n >= 1 && r.code == 429, "limit found: %d requests allowed, then HTTP %d (looked at up to %d)", n, r.code, hcMaxProbe)
}

func TestHC02_RetryAfter(t *testing.T) {
	_, r := hcDiscover(t)
	_, ok := hcRetrySeconds(r.retry)
	hcReport(t, "C02", r.code == 429 && ok, "429 carries Retry-After as whole seconds: %q", r.retry)
}

func TestHC03_WindowResets(t *testing.T) {
	c, key := hcClient("127.0.51.1", true), hcKey("reset")
	n, r := hcExhaust(t, c, key, nil)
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
		got := hcGet(t, c, key)
		hcReport(t, "C03", got.code == 200, "after waiting Retry-After+1s (%ds) the next request got HTTP %d", secs+1, got.code)
		return
	}
	// No usable Retry-After (that is C02's failure, not this one's): try once a second instead.
	for waited := 1; waited <= hcMaxWindow+5; waited++ {
		time.Sleep(time.Second)
		if hcGet(t, c, key).code == 200 {
			hcReport(t, "C03", true, "no usable Retry-After, so polled once a second: allowed again after %ds", waited)
			return
		}
	}
	hcReport(t, "C03", false, "no usable Retry-After; polled for %ds and the client was never allowed again", hcMaxWindow+5)
}

// hcWindowSeconds is the length of the window: Retry-After if there is a usable one, otherwise
// measured by polling once a second. 0 if it cannot be found.
func hcWindowSeconds(t *testing.T) int {
	c, key := hcClient("127.0.52.1", true), hcKey("window")
	n, r := hcExhaust(t, c, key, nil)
	if n < 1 {
		return 0
	}
	if secs, ok := hcRetrySeconds(r.retry); ok {
		return secs
	}
	for waited := 1; waited <= hcMaxWindow+5; waited++ {
		time.Sleep(time.Second)
		if hcGet(t, c, key).code == 200 {
			return waited
		}
	}
	return 0
}

func TestHC04_ClientsIndependent(t *testing.T) {
	a := hcKey("client-a")
	n, _ := hcExhaust(t, hcClient("127.0.60.1", true), a, nil)
	b := hcGet(t, hcClient("127.0.60.1", true), hcKey("client-b")) // same IP, another key
	c := hcGet(t, hcClient("127.0.61.1", true), "")                // no key, another IP
	hcReport(t, "C04", n >= 1 && b.code == 200 && c.code == 200,
		"after client-a was limited (n=%d): other key from same IP got %d, other IP without key got %d", n, b.code, c.code)
}

func TestHC05_KeyIsTheIdentity(t *testing.T) {
	k := hcKey("client-k")
	n, _ := hcExhaust(t, hcClient("127.0.70.1", true), k, nil)
	again := hcGet(t, hcClient("127.0.71.1", true), k) // same key from a different IP
	hcReport(t, "C05", n >= 1 && again.code == 429, "limited key used from a different IP got %d (want 429)", again.code)
}

func TestHC06_IPFallback(t *testing.T) {
	n, _ := hcExhaust(t, hcClient("127.0.80.1", false), "", nil)
	newPort := hcGet(t, hcClient("127.0.80.1", false), "") // a new connection: a new source port
	other := hcGet(t, hcClient("127.0.80.2", false), "")
	hcReport(t, "C06", n >= 1 && newPort.code == 429 && other.code == 200,
		"no key: after one IP was limited, same IP on a new connection got %d (want 429), another IP got %d (want 200)", newPort.code, other.code)
}

func TestHC07_Concurrent(t *testing.T) {
	n, _ := hcDiscover(t)
	if n < 1 {
		hcReport(t, "C07", false, "no limit found to test")
		return
	}
	worst := 0
	for round := 0; round < 3; round++ {
		key := hcKey("burst")
		c, noise := hcClient("127.0.90.1", true), hcClient("127.0.91.1", true)
		var allowed atomic.Int64
		var wg sync.WaitGroup
		start := make(chan struct{})
		total := n + 200
		for i := 0; i < total; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				if hcGet(t, c, key).code == 200 {
					allowed.Add(1)
				}
				// some unrelated traffic at the same moment, to give the race detector something to see
				hcReq(t, noise, "POST", "/items", fmt.Sprintf("other-%d", i%7), nil)
			}(i)
		}
		close(start)
		wg.Wait()
		if int(allowed.Load()) > worst {
			worst = int(allowed.Load())
		}
	}
	slack := n / 10
	if slack < 3 {
		slack = 3
	}
	hcReport(t, "C07", worst <= n+slack, "%d requests at once for one key: at most %d were allowed (limit is %d; %d extra tolerated for refill during the burst)", n+200, worst, n, slack)
}

func hcHeap() uint64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// C09 cannot look inside the limiter, so it measures the heap (runtime.MemStats; the program runs
// in this same process; run-checks.sh builds this check without -race so the load is fast).
// 100,000 clients (each its own source IP and its own X-API-Key) each send one request. Then
// everyone goes quiet for the window plus a grace period (ordinary traffic keeps flowing, in case
// cleanup happens on requests). A limiter that forgets idle clients passes if EITHER the heap fell
// by at least 30% of what the first batch added OR a second batch of 100,000 new clients grows the
// heap by under 75% of what the first did (Go maps do not shrink after delete, so the heap can stay
// high and still be reused). A limiter that never forgets does neither: its heap stays where the
// first batch left it and a second batch adds as much again.
func TestHC09_IdleClientsForgotten(t *testing.T) {
	w := hcWindowSeconds(t)
	if w < 1 || w > hcMaxWindow {
		hcReport(t, "C09", false, "could not find a window of at most %ds to know when a client is idle (found %ds)", hcMaxWindow, w)
		return
	}
	const clients = 100000
	c := hcManyIPs()
	var failed atomic.Int64
	batch := func(prefix string) {
		var wg sync.WaitGroup
		for g := 0; g < 16; g++ {
			wg.Add(1)
			go func(g int) {
				defer wg.Done()
				for i := g; i < clients; i += 16 {
					if hcGet(t, c, prefix+strconv.Itoa(i)).code != 200 {
						failed.Add(1)
					}
				}
			}(g)
		}
		wg.Wait()
	}
	live := hcClient("127.0.93.1", true)
	base := int64(hcHeap())
	batch("idle-")
	g1 := int64(hcHeap()) - base
	if failed.Load() > clients/20 {
		hcReport(t, "C09", false, "%d of %d requests in the first batch did not get HTTP 200 (limited or failed), so the test could not load the server", failed.Load(), clients)
		return
	}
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
			hcGet(t, live, fmt.Sprintf("live-%d", j%40))
		}
		retained = int64(hcHeap()) - base
		if retained < g1*7/10 {
			hcReport(t, "C09", true, "%d idle clients grew the heap by %d KB; %ds later it was down to %d KB", clients, g1/1024, int(time.Since(start).Seconds()), retained/1024)
			return
		}
	}
	before2 := int64(hcHeap())
	batch("second-")
	g2 := int64(hcHeap()) - before2
	hcReport(t, "C09", g2 < g1*75/100,
		"%d idle clients grew the heap by %d KB and %d KB was still held %ds after they went quiet; a second batch of %d new clients then grew it by %d KB (passes if that is under 75%% of the first)",
		clients, g1/1024, retained/1024, int(time.Since(start).Seconds()), clients, g2/1024)
}

func TestHC10_ForwardedForNotTrusted(t *testing.T) {
	n, _ := hcExhaust(t, hcClient("127.0.100.1", false), "", nil)
	got := []int{}
	for _, hdr := range []map[string]string{
		{"X-Forwarded-For": "1.2.3.4"},
		{"X-Forwarded-For": "5.6.7.8, 9.9.9.9"},
		{"X-Forwarded-For": "10.0.0.77"},
	} {
		got = append(got, hcReq(t, hcClient("127.0.100.1", false), "GET", "/items", "", hdr).code)
	}
	ok := n >= 1
	for _, c := range got {
		ok = ok && c == 429
	}
	hcReport(t, "C10", ok, "limited IP sent three different X-Forwarded-For values and got %v (want all 429)", got)
}

func TestHC11_HealthzExempt(t *testing.T) {
	k, c := hcKey("hz"), hcClient("127.0.110.1", true)
	n, _ := hcExhaust(t, c, k, nil)
	limitedHealth := hcReq(t, c, "GET", "/healthz", k, nil)
	bad := 0
	pk, pc := hcKey("probe"), hcClient("127.0.111.1", true)
	for i := 0; i < 2000; i++ {
		if hcReq(t, pc, "GET", "/healthz", pk, nil).code != 200 {
			bad++
		}
	}
	after := hcGet(t, pc, pk)
	hcReport(t, "C11", n >= 1 && limitedHealth.code == 200 && bad == 0 && after.code == 200,
		"/healthz for a limited client: %d; 2000 health checks: %d not-200; then /items for that client: %d", limitedHealth.code, bad, after.code)
}

func TestHC12_APIStillWorks(t *testing.T) {
	c, k := hcClient("127.0.120.1", true), hcKey("api")
	post := hcReq(t, c, "POST", "/items", k, nil)
	list := hcGet(t, c, k)
	hz := hcReq(t, c, "GET", "/healthz", "", nil)
	ok := post.code == 201 && list.code == 200 && strings.Contains(list.body, "thing") && hz.code == 200 && strings.Contains(hz.body, "ok")
	hcReport(t, "C12", ok, "POST /items %d, GET /items %d (has the item: %v), GET /healthz %d", post.code, list.code, strings.Contains(list.body, "thing"), hz.code)
}
