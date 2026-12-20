// Prometheus metrics with client_golang: a counter with labels, a histogram, a registry of
// our own, and one scrape of /metrics through httptest.
package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "books_http_requests_total",
		Help: "HTTP requests served, by route and status code.",
	}, []string{"route", "code"})
	duration = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "books_http_request_duration_seconds",
		Help:    "Time to serve a request.",
		Buckets: []float64{0.01, 0.05, 0.1},
	})
	failures = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "books_db_errors_total",
		Help: "Database errors, by operation.",
	}, []string{"op"})
)

func book(w http.ResponseWriter, r *http.Request) {
	code := http.StatusOK
	if r.PathValue("id") != "1" {
		code = http.StatusNotFound
	}
	w.WriteHeader(code)
	requests.WithLabelValues("/books/{id}", strconv.Itoa(code)).Inc()
	// A real handler measures itself; fixed values keep the output the same on every run:
	// prometheus.NewTimer(duration).ObserveDuration()
	duration.Observe((20 * time.Millisecond).Seconds())
}

func main() {
	reg := prometheus.NewRegistry() // only what we register: no go_* or process_* metrics
	reg.MustRegister(requests, duration, failures)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{id}", book)
	mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for _, id := range []string{"1", "1", "2"} {
		res, err := http.Get(srv.URL + "/books/" + id)
		if err != nil {
			panic(err)
		}
		res.Body.Close()
	}

	// The scrape Prometheus would make.
	res, err := http.Get(srv.URL + "/metrics")
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	fmt.Println(res.Status, res.Header.Get("Content-Type"))
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "books_") || strings.HasPrefix(sc.Text(), "# HELP") {
			fmt.Println(sc.Text())
		}
	}
}
