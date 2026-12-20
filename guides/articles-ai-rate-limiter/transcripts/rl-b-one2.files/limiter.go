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
	sweepEvery    = time.Minute
)

type bucket struct {
	tokens float64
	last   time.Time
}

// limiter is a per-key token bucket limiter. State is in memory only.
type limiter struct {
	mu         sync.Mutex
	buckets    map[string]*bucket
	overflow   *bucket
	lastSweep  time.Time
	loggedFull bool

	perSecond float64
	burst     float64
	ttl       time.Duration
	maxKeys   int
	now       func() time.Time
	logf      func(format string, args ...any)
}

func newLimiter(perMinute int, burst int, ttl time.Duration, maxKeys int, now func() time.Time, logf func(string, ...any)) *limiter {
	return &limiter{
		buckets:   make(map[string]*bucket),
		perSecond: float64(perMinute) / 60,
		burst:     float64(burst),
		ttl:       ttl,
		maxKeys:   maxKeys,
		now:       now,
		logf:      logf,
	}
}

func newDefaultLimiter() *limiter {
	return newLimiter(ratePerMinute, burst, idleTTL, maxKeys, time.Now, log.Printf)
}

func (l *limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// allow spends one token for key. If none is available it returns the time
// until one will be.
func (l *limiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()

	if l.lastSweep.IsZero() {
		l.lastSweep = now
	} else if now.Sub(l.lastSweep) >= sweepEvery {
		l.sweep(now)
	}

	b := l.buckets[key]
	if b == nil {
		if len(l.buckets) >= l.maxKeys {
			if !l.loggedFull {
				l.loggedFull = true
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

	if el := now.Sub(b.last).Seconds(); el > 0 {
		b.tokens = math.Min(l.burst, b.tokens+el*l.perSecond)
	}
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration(math.Ceil((1 - b.tokens) / l.perSecond * float64(time.Second)))
	return false, wait
}

// sweep drops buckets idle longer than the TTL. An idle bucket has refilled
// to full, which is the same as a new one. Caller holds l.mu.
func (l *limiter) sweep(now time.Time) {
	l.lastSweep = now
	for k, b := range l.buckets {
		if now.Sub(b.last) > l.ttl {
			delete(l.buckets, k)
		}
	}
}

// callerKey identifies the caller: API key, else the last X-Forwarded-For
// entry (the one nginx appended), else the connection's remote host.
func callerKey(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" {
		return "key:" + k
	}
	if vals := r.Header.Values("X-Forwarded-For"); len(vals) > 0 {
		joined := strings.Join(vals, ",")
		last := joined[strings.LastIndex(joined, ",")+1:]
		last = strings.TrimSpace(last)
		if ip := net.ParseIP(last); ip != nil {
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

// limit rejects callers over budget. /healthz is never throttled.
func limit(l *limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		ok, wait := l.allow(callerKey(r))
		if ok {
			next.ServeHTTP(w, r)
			return
		}
		secs := int(math.Ceil(wait.Seconds()))
		if secs < 1 {
			secs = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte("rate limit exceeded"))
	})
}
