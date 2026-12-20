package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/gojek/heimdall/v8/hystrix"
)

func main() {
	// A stand-in for an API that is down: every request gets a 500.
	var reached atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := hystrix.NewClient(
		hystrix.WithCommandName("flaky-api"),
		hystrix.WithHTTPTimeout(time.Second),
	)

	const calls = 30
	shortCircuited := 0
	for i := 0; i < calls; i++ {
		_, err := client.Get(srv.URL, http.Header{})
		if err != nil && err.Error() == "hystrix: circuit open" {
			shortCircuited++
		}
		time.Sleep(5 * time.Millisecond)
	}

	fmt.Println("calls made:                ", calls)
	fmt.Println("requests the server saw:   ", reached.Load())
	fmt.Println("calls refused without one: ", shortCircuited)
}
