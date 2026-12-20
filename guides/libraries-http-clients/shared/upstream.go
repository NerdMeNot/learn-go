// upstream is a test server that fails on purpose, so a client's timeouts and
// retries can be watched. It prints one line for every request it receives.
//
//	/flaky?fail=N[&after=S]  503 for the first N requests (Retry-After: S if given), then 200
//	/busy                    429 with Retry-After: 1 the first time, then 200
//	/echo?fail=N             like /flaky, and the 200 says how many body bytes arrived
//	/slow                    waits 2s before answering (or until the client gives up)
//	/reset                   closes the connection without answering
//	/missing                 404
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

type upstream struct {
	*httptest.Server
	mu   sync.Mutex
	hits map[string]int
}

func newUpstream() *upstream {
	u := &upstream{hits: map[string]int{}}
	u.Server = httptest.NewServer(http.HandlerFunc(u.serve))
	return u
}

// hide replaces the server's random address in s, so output is the same on every run.
func (u *upstream) hide(s string) string {
	return strings.ReplaceAll(s, u.URL, "http://upstream")
}

func (u *upstream) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	u.mu.Lock()
	u.hits[r.URL.String()]++
	n := u.hits[r.URL.String()]
	u.mu.Unlock()
	fail, _ := strconv.Atoi(r.URL.Query().Get("fail"))
	logf := func(status string) {
		fmt.Printf("    server: %s %s, request %d -> %s\n", r.Method, r.URL, n, status)
	}

	switch r.URL.Path {
	case "/flaky", "/echo":
		if n <= fail {
			if s := r.URL.Query().Get("after"); s != "" {
				w.Header().Set("Retry-After", s)
			}
			logf("503")
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		logf("200")
		if r.URL.Path == "/echo" {
			fmt.Fprintf(w, "got %d bytes: %q", len(body), body)
			return
		}
		fmt.Fprint(w, "ok")
	case "/busy":
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			logf("429 Retry-After: 1")
			http.Error(w, "slow down", http.StatusTooManyRequests)
			return
		}
		logf("200")
		fmt.Fprint(w, "ok")
	case "/slow":
		logf("waiting 2s")
		select {
		case <-time.After(2 * time.Second):
			fmt.Fprint(w, "finally")
		case <-r.Context().Done():
		}
	case "/reset":
		logf("connection closed")
		conn, _, _ := w.(http.Hijacker).Hijack()
		conn.Close()
	default:
		logf("404")
		http.NotFound(w, r)
	}
}
