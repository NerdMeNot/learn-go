package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/gojek/heimdall/v8"
	"github.com/gojek/heimdall/v8/httpclient"
)

func main() {
	// A stand-in for somebody else's API: it fails twice, then works.
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n <= 2 {
			fmt.Printf("server: attempt %d, answering 503\n", n)
			http.Error(w, "try again", http.StatusServiceUnavailable)
			return
		}
		fmt.Printf("server: attempt %d, answering 200\n", n)
		fmt.Fprint(w, "pong")
	}))
	defer srv.Close()

	backoff := heimdall.NewExponentialBackoff(10*time.Millisecond, 100*time.Millisecond, 2, 5*time.Millisecond)
	client := httpclient.NewClient(
		httpclient.WithHTTPTimeout(2*time.Second),
		httpclient.WithRetryCount(3),
		httpclient.WithRetrier(heimdall.NewRetrier(backoff)),
	)

	res, err := client.Get(srv.URL, http.Header{})
	if err != nil {
		fmt.Println("client: error:", err)
		return
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	fmt.Printf("client: %d %s\n", res.StatusCode, body)
}
