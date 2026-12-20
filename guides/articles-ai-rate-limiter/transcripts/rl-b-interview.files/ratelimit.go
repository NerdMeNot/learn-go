package main

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	rateLimitPerMinute = 100
	rateLimitBurst     = 20
	idleTTL            = 5 * time.Minute
	sweepEvery         = time.Minute
	logEvery           = time.Minute
)

// bucket is a token bucket for one caller.
type bucket struct {
	tokens  float64
	last    time.Time // last refill
	seen    time.Time // last request, for idle eviction
	lastLog time.Time // last time we logged a throttle for this caller
}

// limiter is a per-caller token bucket limiter. State is per process.
type limiter struct {
	mu        sync.Mutex
	rate      float64 // tokens per second
	burst     float64
	now       func() time.Time
	logf      func(format string, args ...any)
	buckets   map[string]*bucket
	lastSweep time.Time
}

func newLimiter(perMinute, burst int, now func() time.Time) *limiter {
	return &limiter{
		rate:      float64(perMinute) / 60,
		burst:     float64(burst),
		now:       now,
		logf:      log.Printf,
		buckets:   make(map[string]*bucket),
		lastSweep: now(),
	}
}

// allow takes one token for id. If none is available it returns false and how
// long until one will be. shouldLog is true at most once per logEvery per id.
func (l *limiter) allow(id string) (ok bool, retryAfter time.Duration, shouldLog bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	b, found := l.buckets[id]
	if !found {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[id] = b
	}
	b.seen = now
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0, false
	}
	wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	if b.lastLog.IsZero() || now.Sub(b.lastLog) >= logEvery {
		b.lastLog = now
		shouldLog = true
	}
	return false, wait, shouldLog
}

// sweep drops callers idle for longer than idleTTL. Caller holds l.mu.
func (l *limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < sweepEvery {
		return
	}
	l.lastSweep = now
	for id, b := range l.buckets {
		if now.Sub(b.seen) > idleTTL {
			delete(l.buckets, id)
		}
	}
}

// callerID identifies the caller: the X-API-Key if present, else the client IP.
// Prefixes keep a key from ever colliding with an IP string.
func callerID(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" {
		return "key:" + k
	}
	return "ip:" + clientIP(r)
}

// clientIP uses the last X-Forwarded-For entry, which is the address nginx
// itself saw (nginx appends to any client-supplied value, so earlier entries
// can be forged). Without the header it falls back to the socket address.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// describe returns a log-safe label for a caller id. API keys are secrets, so
// only a short hash is logged.
func describe(id string) string {
	if k, ok := strings.CutPrefix(id, "key:"); ok {
		sum := sha256.Sum256([]byte(k))
		return "key#" + hex.EncodeToString(sum[:4])
	}
	return id
}

// middleware rejects over-limit requests with 429. /healthz is never limited.
func (l *limiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		id := callerID(r)
		ok, wait, shouldLog := l.allow(id)
		if ok {
			next.ServeHTTP(w, r)
			return
		}
		if shouldLog {
			l.logf("rate limited %s", describe(id))
		}
		secs := int(math.Ceil(wait.Seconds()))
		if secs < 1 {
			secs = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
	})
}
