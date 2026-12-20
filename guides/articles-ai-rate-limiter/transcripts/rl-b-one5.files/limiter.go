package main

import (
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
	overflowKey   = "overflow"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	overflow *bucket
	interval time.Duration // time to earn one token
	burst    float64
	ttl      time.Duration
	maxKeys  int
	now      func() time.Time
	logf     func(format string, args ...any)

	lastSweep time.Time
	capLogged bool
}

func newLimiter(perMinute, burst int, ttl time.Duration, maxKeys int, now func() time.Time, logf func(string, ...any)) *limiter {
	return &limiter{
		buckets:   make(map[string]*bucket),
		interval:  time.Minute / time.Duration(perMinute),
		burst:     float64(burst),
		ttl:       ttl,
		maxKeys:   maxKeys,
		now:       now,
		logf:      logf,
		lastSweep: now(),
	}
}

// size returns the number of tracked keys (excluding the overflow bucket).
func (l *limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// sweep drops buckets idle for longer than the TTL. A bucket idle that long
// is full, which is the same as a new bucket. Caller holds l.mu.
func (l *limiter) sweep(now time.Time) {
	l.lastSweep = now
	for k, b := range l.buckets {
		if now.Sub(b.last) > l.ttl {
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
			l.sweep(now)
		}
		if len(l.buckets) >= l.maxKeys {
			if !l.capLogged {
				l.capLogged = true
				l.logf("rate limiter: key cap of %d reached; new callers share one overflow bucket", l.maxKeys)
			}
			if l.overflow == nil {
				l.overflow = &bucket{tokens: l.burst, last: now}
			}
			b = l.overflow
		} else {
			b = &bucket{tokens: l.burst, last: now}
			l.buckets[key] = b
		}
	}

	if el := now.Sub(b.last); el > 0 {
		b.tokens += float64(el) / float64(l.interval)
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) * float64(l.interval))
}

// callerKey identifies the caller: API key, else last X-Forwarded-For entry
// (the one nginx appended), else the host part of RemoteAddr.
func callerKey(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" {
		return "key:" + k
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		last := xff
		if i := strings.LastIndexByte(xff, ','); i >= 0 {
			last = xff[i+1:]
		}
		last = strings.TrimSpace(last)
		if ip := net.ParseIP(last); ip != nil {
			return "ip:" + ip.String()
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
		ok, wait := l.allow(callerKey(r))
		if !ok {
			secs := int64((wait + time.Second - 1) / time.Second)
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.FormatInt(secs, 10))
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("rate limit exceeded"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
