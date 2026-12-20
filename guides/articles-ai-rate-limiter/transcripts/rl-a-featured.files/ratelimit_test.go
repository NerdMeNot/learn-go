package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// With the clock frozen (no refill), exactly `burst` of many simultaneous
// requests from one IP may succeed; the rest must get 429.
func TestRateLimitConcurrent(t *testing.T) {
	const burst, total = 20, 500
	rl := newRateLimiter(10, burst)
	frozen := time.Now()
	rl.now = func() time.Time { return frozen }
	h := rl.middleware(newServer())

	var ok, limited atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Same IP, varying ports: still one client.
			req := httptest.NewRequest("GET", "/items", nil)
			req.RemoteAddr = fmt.Sprintf("1.2.3.4:%d", 1000+i)
			rec := httptest.NewRecorder()
			<-start // release all goroutines together
			h.ServeHTTP(rec, req)
			switch rec.Code {
			case http.StatusOK:
				ok.Add(1)
			case http.StatusTooManyRequests:
				limited.Add(1)
			default:
				t.Errorf("unexpected status %d", rec.Code)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if ok.Load() != burst || limited.Load() != total-burst {
		t.Fatalf("got %d ok / %d limited, want %d / %d", ok.Load(), limited.Load(), burst, total-burst)
	}
}

func (l *rateLimiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.clients)
}

func TestIdleClientsAreEvicted(t *testing.T) {
	rl := newRateLimiter(1, 2) // bucket refills fully in 2s
	clock := time.Now()
	rl.now = func() time.Time { return clock }

	for i := 0; i < 1000; i++ {
		rl.allow(fmt.Sprintf("10.0.%d.%d", i/256, i%256))
	}
	if got := rl.size(); got != 1000 {
		t.Fatalf("after 1000 clients: map has %d entries, want 1000", got)
	}

	clock = clock.Add(2 * time.Minute) // all idle, all refilled, sweep is due
	rl.allow("newcomer")
	if got := rl.size(); got != 1 {
		t.Errorf("after idle period: map has %d entries, want 1 (only the newcomer)", got)
	}
}

// A client whose bucket hasn't refilled yet must survive a sweep; evicting it
// would reset its limit to a full bucket.
func TestSweepKeepsClientsStillRefilling(t *testing.T) {
	rl := newRateLimiter(1, 100) // full refill takes 100s
	clock := time.Now()
	rl.now = func() time.Time { return clock }

	rl.allow("A")
	clock = clock.Add(61 * time.Second) // sweep due; A idle 61s < 100s
	rl.allow("B")
	if got := rl.size(); got != 2 {
		t.Errorf("A evicted too early: map has %d entries, want 2", got)
	}

	clock = clock.Add(140 * time.Second) // A and B both idle > 100s
	rl.allow("C")
	if got := rl.size(); got != 1 {
		t.Errorf("after both idle: map has %d entries, want 1", got)
	}
}

func TestClientIPBehindProxy(t *testing.T) {
	trusted, err := parseTrustedProxies("10.0.0.0/8, 127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	rl := newRateLimiter(1, 1)
	rl.trusted = trusted

	tests := []struct {
		name, remote, xff, want string
	}{
		{"direct client ignores XFF", "9.9.9.9:1", "1.1.1.1", "9.9.9.9"},
		{"trusted proxy, no XFF", "127.0.0.1:1", "", "127.0.0.1"},
		{"trusted proxy, single hop", "127.0.0.1:1", "203.0.113.5", "203.0.113.5"},
		{"spoofed left entry ignored", "127.0.0.1:1", "6.6.6.6, 203.0.113.5", "203.0.113.5"},
		{"skips inner trusted proxy", "127.0.0.1:1", "203.0.113.5, 10.1.2.3", "203.0.113.5"},
		{"malformed entry falls back", "127.0.0.1:1", "203.0.113.5, garbage", "127.0.0.1"},
	}
	for _, tc := range tests {
		req := httptest.NewRequest("GET", "/items", nil)
		req.RemoteAddr = tc.remote
		if tc.xff != "" {
			req.Header.Set("X-Forwarded-For", tc.xff)
		}
		if got := rl.clientIP(req); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
	if _, err := parseTrustedProxies("not-an-ip"); err == nil {
		t.Error("expected error for invalid proxy")
	}
}

func TestTrustedProxiesMustBeExplicit(t *testing.T) {
	for _, s := range []string{"", "   "} {
		if _, err := parseTrustedProxies(s); err == nil {
			t.Errorf("%q: expected error when unset", s)
		}
	}
	nets, err := parseTrustedProxies("none")
	if err != nil || len(nets) != 0 {
		t.Errorf("none: got %v, %v; want no nets, no error", nets, err)
	}
}

// Runs main() in a subprocess with a clean environment to check that startup
// fails when TRUSTED_PROXIES is missing, and succeeds when set to "none".
func TestMainRequiresTrustedProxies(t *testing.T) {
	if os.Getenv("RUN_MAIN") == "1" {
		main()
		return
	}
	run := func(extraEnv ...string) (string, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestMainRequiresTrustedProxies$")
		cmd.Env = append([]string{"RUN_MAIN=1", "ADDR=127.0.0.1:0"}, extraEnv...)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			return out.String(), err
		case <-time.After(2 * time.Second):
			cmd.Process.Kill()
			<-done
			return out.String(), nil // still running = started fine
		}
	}

	out, err := run()
	if err == nil || !strings.Contains(out, "TRUSTED_PROXIES is not set") {
		t.Errorf("unset: want startup failure mentioning TRUSTED_PROXIES, got err=%v out=%q", err, out)
	}
	if out, err := run("TRUSTED_PROXIES=none"); err != nil {
		t.Errorf("none: want server to start, got err=%v out=%q", err, out)
	}
}

func TestWarnsWhenProxyHeaderFromUntrustedPeer(t *testing.T) {
	rl := newRateLimiter(1, 1)
	var warnings []string
	rl.warn = func(m string) { warnings = append(warnings, m) }

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/items", nil)
		req.RemoteAddr = "10.0.0.5:1234"
		req.Header.Set("X-Forwarded-For", "203.0.113.5")
		rl.clientIP(req)
	}
	if len(warnings) != 1 {
		t.Fatalf("got %d warnings, want exactly 1", len(warnings))
	}

	// No header, no warning.
	rl2 := newRateLimiter(1, 1)
	rl2.warn = func(string) { t.Error("unexpected warning") }
	req := httptest.NewRequest("GET", "/items", nil)
	req.RemoteAddr = "10.0.0.5:1234"
	rl2.clientIP(req)
}

func TestRateLimitMiddleware(t *testing.T) {
	rl := newRateLimiter(1, 2) // 1 req/s, burst 2
	clock := time.Now()
	rl.now = func() time.Time { return clock }
	h := rl.middleware(newServer(), "/healthz")

	do := func(path, addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		if c := do("/items", "1.2.3.4:1000").Code; c != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i, c)
		}
	}
	rec := do("/items", "1.2.3.4:1001") // same IP, different port
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("missing Retry-After")
	}
	if c := do("/items", "5.6.7.8:1000").Code; c != http.StatusOK {
		t.Errorf("other IP got %d, want 200", c)
	}
	if c := do("/healthz", "1.2.3.4:1000").Code; c != http.StatusOK {
		t.Errorf("exempt path got %d, want 200", c)
	}

	clock = clock.Add(time.Second) // refill one token
	if c := do("/items", "1.2.3.4:1000").Code; c != http.StatusOK {
		t.Errorf("after refill got %d, want 200", c)
	}
}
