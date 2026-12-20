// What SetCommonRetryCount retries, and what it does not. Each case gets its own
// server that answers 503 (with Retry-After: 1) twice, then 200, and counts the
// requests it sees.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/imroc/req/v3"
)

type flaky struct {
	mu    sync.Mutex
	seen  []string
	after int // answer 200 once this many requests have failed
}

func (f *flaky) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.seen = append(f.seen, r.Method)
	n := len(f.seen)
	f.mu.Unlock()
	if n <= f.after {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "try again", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprint(w, "ok")
}

func try(name string, client *req.Client, method string) {
	f := &flaky{after: 2}
	srv := httptest.NewServer(f)
	defer srv.Close()

	start := time.Now()
	r := client.R()
	if method == http.MethodPost {
		r.SetBody("amount=500")
	}
	resp, err := r.Send(method, srv.URL)
	if err != nil {
		fmt.Println(name, "error:", err)
		return
	}
	fmt.Printf("%s\n  answer: %s\n  server saw: %s\n  took under a second: %v\n",
		name, resp.Status, strings.Join(f.seen, " "), time.Since(start) < time.Second)
}

func main() {
	countOnly := req.C().SetCommonRetryCount(3)
	try("retry count 3, nothing else (GET)", countOnly, http.MethodGet)

	withCondition := req.C().
		SetCommonRetryCount(3).
		AddCommonRetryCondition(func(resp *req.Response, err error) bool {
			return err != nil || resp.StatusCode >= 500
		})
	try("retry count 3 and a condition for 5xx (GET)", withCondition, http.MethodGet)
	try("the same client (POST)", withCondition, http.MethodPost)
}
