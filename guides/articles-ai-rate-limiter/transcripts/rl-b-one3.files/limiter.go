package main

import (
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
	ratePerMinute = 100
	burst         = 20
	idleTTL       = 10 * time.Minute
	maxKeys       = 100_000
	sweepInterval = time.Minute
)

type bucket struct {
	tokens float64
	last   time.Time
}

// limiter is a per-key token bucket limiter. All state is in memory and
// refill and eviction are computed lazily inside allow, so there are no
// background goroutines.
type limiter struct {
	mu        sync.Mutex
	perToken  float64 // nanoseconds per token
	burst     float64
	ttl       time.Duration
	maxKeys   int
	now       func() time.Time
	logf      func(string, ...any)
	buckets   map[string]*bucket
	overflow  *bucket
	lastSweep time.Time
	capLogged bool
}

func newLimiter(perMinute, burst int, ttl time.Duration, maxKeys int, now func() time.Time, logf func(string, ...any)) *limiter {
	if now == nil {
		now = time.Now
	}
	if logf == nil {
		logf = log.Printf
	}
	return &limiter{
		perToken:  float64(time.Minute) / float64(perMinute),
		burst:     float64(burst),
		ttl:       ttl,
		maxKeys:   maxKeys,
		now:       now,
		logf:      logf,
		buckets:   make(map[string]*bucket),
		lastSweep: now(),
	}
}

func (l *limiter) refill(b *bucket, now time.Time) {
	if el := now.Sub(b.last); el > 0 {
		b.tokens = math.Min(l.burst, b.tokens+float64(el)/l.perToken)
		b.last = now
	}
}

func (l *limiter) take(b *bucket, now time.Time) (bool, time.Duration) {
	l.refill(b, now)
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration(math.Ceil((1 - b.tokens) * l.perToken))
}

// sweep drops buckets that have been full for longer than the TTL. Caller
// holds l.mu.
func (l *limiter) sweep(now time.Time) {
	l.lastSweep = now
	for k, b := range l.buckets {
		fullAt := b.last.Add(time.Duration((l.burst - b.tokens) * l.perToken))
		if now.Sub(fullAt) > l.ttl {
			delete(l.buckets, k)
		}
	}
}

func (l *limiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.lastSweep) >= sweepInterval {
		l.sweep(now)
	}
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.maxKeys {
			if !l.capLogged {
				l.capLogged = true
				l.logf("rate limiter: key cap of %d reached; new keys share one overflow bucket", l.maxKeys)
			}
			if l.overflow == nil {
				l.overflow = &bucket{tokens: l.burst, last: now}
			}
			return l.take(l.overflow, now)
		}
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	return l.take(b, now)
}

func (l *limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// callerKey identifies the caller: API key, else the last X-Forwarded-For
// entry (the one nginx appended), else the host of RemoteAddr.
func callerKey(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" {
		return "key:" + k
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		last := xff[strings.LastIndexByte(xff, ',')+1:]
		last = strings.TrimSpace(last)
		if net.ParseIP(last) != nil {
			return "ip:" + last
		}
	}
	host := r.RemoteAddr
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "" {
		host = "unknown"
	}
	return "ip:" + host
}

func limit(l *limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		ok, retry := l.allow(callerKey(r))
		if !ok {
			secs := int(math.Ceil(retry.Seconds()))
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("rate limit exceeded"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
