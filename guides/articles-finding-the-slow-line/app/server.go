package shop

import (
	"log/slog"
	"net/http"
	"net/http/pprof"
)

// NewServer wires the API: /search and /metrics, plus /debug/ for profiling.
func NewServer(s *Store, log *slog.Logger) http.Handler {
	m := NewMetrics()
	mux := http.NewServeMux()
	mux.Handle("GET /search", Observe(log, m, http.HandlerFunc(s.Search)))
	mux.Handle("GET /metrics", m)
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/runtime", runtimeStats)
	return mux
}
