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

// bucket uses GCRA: tat is the time at which the bucket would be full again
// to empty. All arithmetic is integer, so refill is exact.
type bucket struct {
	tat time.Time
}

type limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	overflow  bucket
	interval  time.Duration // time per token
	tolerance time.Duration // burst * interval
	ttl       time.Duration
	maxKeys   int
	now       func() time.Time
	logf      func(string, ...any)
	lastSweep time.Time
	capLogged bool
}

func newLimiter(perMinute, burstSize int, ttl time.Duration, maxK int, now func() time.Time, logf func(string, ...any)) *limiter {
	iv := time.Minute / time.Duration(perMinute)
	return &limiter{
		buckets:   make(map[string]*bucket),
		interval:  iv,
		tolerance: iv * time.Duration(burstSize),
		ttl:       ttl,
		maxKeys:   maxK,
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

func (b *bucket) take(now time.Time, interval, tolerance time.Duration) (bool, time.Duration) {
	tat := b.tat
	if tat.Before(now) {
		tat = now
	}
	newTat := tat.Add(interval)
	if over := newTat.Sub(now) - tolerance; over > 0 {
		return false, over
	}
	b.tat = newTat
	return true, 0
}

func (l *limiter) sweep(now time.Time) {
	for k, b := range l.buckets {
		// Bucket is full (same as new) once tat <= now; idle if that was > ttl ago.
		if now.Sub(b.tat) > l.ttl {
			delete(l.buckets, k)
		}
	}
	l.lastSweep = now
}

func (l *limiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.lastSweep) >= sweepEvery {
		l.sweep(now)
	}
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.maxKeys {
			if !l.capLogged {
				l.capLogged = true
				l.logf("rate limiter: key cap %d reached; new callers share one overflow bucket", l.maxKeys)
			}
			return l.overflow.take(now, l.interval, l.tolerance)
		}
		b = &bucket{}
		l.buckets[key] = b
	}
	return b.take(now, l.interval, l.tolerance)
}

func callerKey(r *http.Request) string {
	if k := r.Header.Get("X-API-Key"); k != "" {
		return "key:" + k
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		last := strings.TrimSpace(parts[len(parts)-1])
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

func newRealLimiter() *limiter {
	log.Printf("rate limit: %d/min burst %d idleTTL %s maxKeys %d", ratePerMinute, burst, idleTTL, maxKeys)
	return newLimiter(ratePerMinute, burst, idleTTL, maxKeys, time.Now, log.Printf)
}
