package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gojek/heimdall/v8/hystrix"
)

func newClient(opts ...hystrix.Option) *hystrix.Client {
	return hystrix.NewClient(append(opts, hystrix.WithHTTPTimeout(time.Second))...)
}

func scenario(label string, badOpts, goodOpts []hystrix.Option) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "fine")
	}))
	defer good.Close()

	badClient := newClient(badOpts...)
	goodClient := newClient(goodOpts...)

	for i := 0; i < 30; i++ {
		badClient.Get(bad.URL, http.Header{})
		time.Sleep(5 * time.Millisecond)
	}

	res, err := goodClient.Get(good.URL, http.Header{})
	fmt.Println(label)
	if err != nil {
		fmt.Println("  healthy service:", err)
		return
	}
	res.Body.Close()
	fmt.Println("  healthy service:", res.Status)
}

func main() {
	scenario("no command names:", nil, nil)
	scenario("a name for each service:",
		[]hystrix.Option{hystrix.WithCommandName("payments")},
		[]hystrix.Option{hystrix.WithCommandName("search")},
	)
}
