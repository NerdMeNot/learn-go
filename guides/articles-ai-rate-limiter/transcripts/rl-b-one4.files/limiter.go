package main

import (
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
	sweepEvery    = time.Minute
)

type bucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	overflow  *bucket
	rate      float64 // tokens per minute
	burst     float64
	ttl       time.Duration
	maxKeys   int
	now       func() time.Time
	logf      func(format string, args ...any)
	lastSweep time.Time
	capLogged bool
}

func newLimiter(rate, burst int, ttl time.Duration, maxKeys int, now func() time.Time, logf func(string, ...any)) *limiter {
	return &limiter{
		buckets:   make(map[string]*bucket),
		rate:      float64(rate),
		burst:     float64(burst),
		ttl:       ttl,
		maxKeys:   maxKeys,
		now:       now,
		logf:      logf,
		lastSweep: now(),
	}
}

func (l *limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// refill brings b up to date at time t. Caller holds l.mu.
func (l *limiter) refill(b *bucket, t time.Time) {
	if el := t.Sub(b.last); el > 0 {
		b.tokens = math.Min(l.burst, b.tokens+float64(el.Nanoseconds())*l.rate/float64(time.Minute))
		b.last = t
	}
}

// sweep drops buckets that have been full for longer than the TTL.
func (l *limiter) sweep(t time.Time) {
	l.lastSweep = t
	for k, b := range l.buckets {
		// The bucket became full at last + time to refill the missing tokens.
		refillTime := time.Duration((l.burst - b.tokens) / l.rate * float64(time.Minute))
		if t.Sub(b.last.Add(refillTime)) > l.ttl {
			delete(l.buckets, k)
		}
	}
}

func (l *limiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now()
	if t.Sub(l.lastSweep) >= sweepEvery {
		l.sweep(t)
	}
	b := l.buckets[key]
	if b == nil {
		if len(l.buckets) >= l.maxKeys {
			l.sweep(t)
		}
		if len(l.buckets) >= l.maxKeys {
			if !l.capLogged {
				l.capLogged = true
				l.logf("rate limiter: key cap %d reached; new callers share one overflow bucket", l.maxKeys)
			}
			if l.overflow == nil {
				l.overflow = &bucket{tokens: l.burst, last: t}
			}
			b = l.overflow
		} else {
			b = &bucket{tokens: l.burst, last: t}
			l.buckets[key] = b
		}
	}
	l.refill(b, t)
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	need := (1 - b.tokens) / l.rate * float64(time.Minute)
	return false, time.Duration(math.Ceil(need))
}

// callerKey identifies the caller of r.
func callerKey(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" {
		return "key:" + k
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		last := xff[strings.LastIndexByte(xff, ',')+1:]
		if ip := net.ParseIP(strings.TrimSpace(last)); ip != nil {
			return "ip:" + ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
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
