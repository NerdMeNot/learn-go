package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gojek/heimdall/v8"
	"github.com/gojek/heimdall/v8/httpclient"
)

// orderServer is a stand-in for an API behind a flaky gateway: it saves every
// order it receives, but the first two answers never make it back as a 2xx.
func orderServer(created *atomic.Int32) *httptest.Server {
	var hits atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		n := created.Add(1)
		fmt.Printf("  server: saved order #%d (%s)\n", n, body)
		if hits.Add(1) <= 2 {
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
}

func place(label string, client *httpclient.Client) {
	var created atomic.Int32
	srv := orderServer(&created)
	defer srv.Close()

	fmt.Println(label)
	res, err := client.Post(srv.URL, strings.NewReader("1 x coffee"), http.Header{})
	if err != nil {
		fmt.Println("  client: error:", err)
		return
	}
	res.Body.Close()
	fmt.Printf("  client: got %d, orders on the server: %d\n", res.StatusCode, created.Load())
}

func main() {
	retrier := heimdall.NewRetrierFunc(func(int) time.Duration { return 5 * time.Millisecond })

	place("with WithRetryCount(3):", httpclient.NewClient(
		httpclient.WithRetryCount(3),
		httpclient.WithRetrier(retrier),
	))
	place("with no retries:", httpclient.NewClient())
}
