package main

import (
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// bucket is a token bucket for a single client.
type bucket struct {
	tokens float64
	last   time.Time
}

// rateLimiter is a per-client-IP token bucket limiter.
type rateLimiter struct {
	mu      sync.Mutex
	rate    float64 // tokens added per second
	burst   float64 // bucket capacity
	clients map[string]*bucket
	trusted []*net.IPNet // proxies whose X-Forwarded-For is believed
	now     func() time.Time
	sweep   time.Time

	warnOnce sync.Once
	warn     func(string)
}

func newRateLimiter(rate float64, burst int) *rateLimiter {
	return &rateLimiter{
		rate:    rate,
		burst:   float64(burst),
		clients: make(map[string]*bucket),
		now:     time.Now,
		warn:    func(msg string) { log.Print("WARNING: ", msg) },
	}
}

// allow reports whether key may proceed. If not, retry is how long to wait.
func (l *rateLimiter) allow(key string) (ok bool, retry time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.evict(now)

	b, found := l.clients[key]
	if !found {
		b = &bucket{tokens: l.burst, last: now}
		l.clients[key] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	need := (1 - b.tokens) / l.rate
	return false, time.Duration(need * float64(time.Second))
}

// evict drops clients whose buckets have fully refilled, at most once a minute,
// so the map doesn't grow without bound. Caller must hold l.mu.
func (l *rateLimiter) evict(now time.Time) {
	if now.Sub(l.sweep) < time.Minute {
		return
	}
	l.sweep = now
	refill := time.Duration(l.burst / l.rate * float64(time.Second))
	for k, b := range l.clients {
		if now.Sub(b.last) > refill {
			delete(l.clients, k)
		}
	}
}

// parseTrustedProxies parses a comma-separated list of CIDRs or bare IPs.
// It must be set explicitly: empty is an error, and "none" means no proxy is
// trusted (the server is exposed directly). Requiring a choice avoids silently
// rate limiting every user behind a proxy as a single client.
func parseTrustedProxies(s string) ([]*net.IPNet, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("TRUSTED_PROXIES is not set: list your reverse proxy IPs/CIDRs, or set it to \"none\" if clients connect directly")
	}
	if strings.EqualFold(s, "none") {
		return nil, nil
	}
	var nets []*net.IPNet
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			if ip := net.ParseIP(part); ip != nil && ip.To4() != nil {
				part += "/32"
			} else {
				part += "/128"
			}
		}
		_, n, err := net.ParseCIDR(part)
		if err != nil {
			return nil, fmt.Errorf("invalid trusted proxy %q: %w", part, err)
		}
		nets = append(nets, n)
	}
	return nets, nil
}

func (l *rateLimiter) isTrusted(ip net.IP) bool {
	for _, n := range l.trusted {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// clientIP returns the address to rate limit on. X-Forwarded-For is honored
// only when the direct peer is a trusted proxy; the header is then walked from
// the right, skipping trusted proxies, and the first untrusted entry wins.
// Entries further left are client-controlled and never consulted past that.
func (l *rateLimiter) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer == nil || !l.isTrusted(peer) {
		// A forwarding header from an untrusted peer usually means we're behind
		// a proxy that TRUSTED_PROXIES doesn't cover, so all users share one bucket.
		if r.Header.Get("X-Forwarded-For") != "" {
			l.warnOnce.Do(func() {
				l.warn(fmt.Sprintf("request from %s has X-Forwarded-For but that peer is not in TRUSTED_PROXIES; "+
					"if this is your reverse proxy, all clients are being rate limited as one", host))
			})
		}
		return host
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		ip := net.ParseIP(strings.TrimSpace(hops[i]))
		if ip == nil {
			break // malformed entry: stop trusting the chain
		}
		if !l.isTrusted(ip) {
			return ip.String()
		}
	}
	return host
}

// middleware rejects over-limit requests with 429. Paths in exempt skip limiting.
func (l *rateLimiter) middleware(next http.Handler, exempt ...string) http.Handler {
	skip := make(map[string]bool, len(exempt))
	for _, p := range exempt {
		skip[p] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if skip[r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}
		if ok, retry := l.allow(l.clientIP(r)); !ok {
			secs := int(math.Ceil(retry.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
