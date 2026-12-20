package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gojek/heimdall/v8/hystrix"
)

func main() {
	// Start a server and shut it down, so the address refuses connections.
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	client := hystrix.NewClient(
		hystrix.WithCommandName("prices"),
		hystrix.WithHTTPTimeout(time.Second),
		hystrix.WithFallbackFunc(func(err error) error {
			fmt.Println("fallback ran: serving prices from the cache")
			return nil // the fallback worked, so no error
		}),
	)

	res, err := client.Get(url, http.Header{})
	fmt.Println("err == nil:", err == nil)
	fmt.Println("res == nil:", res == nil)

	defer func() { fmt.Println("recovered:", recover()) }()
	fmt.Println("status:", res.StatusCode)
}
