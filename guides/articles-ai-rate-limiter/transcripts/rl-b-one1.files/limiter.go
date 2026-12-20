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

	sweepInterval      = time.Minute // regular amortized sweep
	minForcedSweepGap  = time.Second // limits sweep cost when flooded at the cap
	overflowKey        = "\x00overflow"
	rejectBody         = "rate limit exceeded"
	healthPath         = "/healthz"
	unknownCaller      = "ip:unknown"
	capReachedLogLine  = "rate limiter: key cap (%d) reached; new callers share one overflow bucket"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	overflow  *bucket
	interval  time.Duration // time to refill one token
	burst     float64
	ttl       time.Duration
	maxKeys   int
	now       func() time.Time
	logf      func(string, ...any)
	lastSweep time.Time
	capLogged bool
}

func newLimiter(perMinute, burstSize int, ttl time.Duration, maxTracked int, now func() time.Time, logf func(string, ...any)) *limiter {
	return &limiter{
		buckets:   make(map[string]*bucket),
		interval:  time.Minute / time.Duration(perMinute),
		burst:     float64(burstSize),
		ttl:       ttl,
		maxKeys:   maxTracked,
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

// sweep drops buckets idle for longer than ttl. An idle bucket has long
// since refilled to full, so dropping it is equivalent to keeping it.
// Caller must hold l.mu.
func (l *limiter) sweep(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.last) > l.ttl {
			delete(l.buckets, k)
		}
	}
	l.lastSweep = now
}

// allow reports whether key may proceed. If not, retryAfter is the time
// until the next token is available.
func (l *limiter) allow(key string) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()

	if now.Sub(l.lastSweep) >= sweepInterval {
		l.sweep(now)
	}

	b := l.buckets[key]
	if b == nil {
		if len(l.buckets) >= l.maxKeys && now.Sub(l.lastSweep) >= minForcedSweepGap {
			l.sweep(now)
		}
		if len(l.buckets) >= l.maxKeys {
			if !l.capLogged {
				l.capLogged = true
				l.logf(capReachedLogLine, l.maxKeys)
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

	if elapsed := now.Sub(b.last); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+float64(elapsed)/float64(l.interval))
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) * float64(l.interval))
	return false, wait
}

// callerKey identifies the caller of r.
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
		return unknownCaller
	}
	return "ip:" + host
}

// limit throttles requests per caller, except for /healthz.
func limit(l *limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == healthPath {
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
		w.Write([]byte(rejectBody))
	})
}
