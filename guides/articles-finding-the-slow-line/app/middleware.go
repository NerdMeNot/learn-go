package shop

import (
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Metrics counts requests and their total time, by method, path and status.
type Metrics struct {
	mu     sync.Mutex
	counts map[string]int
	total  map[string]time.Duration
}

func NewMetrics() *Metrics {
	return &Metrics{counts: map[string]int{}, total: map[string]time.Duration{}}
}

func (m *Metrics) Record(method, path string, status int, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := fmt.Sprintf("%s %s %d", method, path, status)
	m.counts[key]++
	m.total[key] += d
}

// ServeHTTP writes the metrics as text, one line per key.
func (m *Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := make([]string, 0, len(m.counts))
	for k := range m.counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "%s count=%d total=%v\n", k, m.counts[k], m.total[k])
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Observe logs every request at debug level and records it in m.
func Observe(log *slog.Logger, m *Metrics, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		d := time.Since(start)
		log.Debug(fmt.Sprintf("%s %s?%s -> %d in %v", r.Method, r.URL.Path, r.URL.RawQuery, sw.status, d))
		m.Record(r.Method, r.URL.Path, sw.status, d)
	})
}
