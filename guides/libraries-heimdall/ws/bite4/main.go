package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gojek/heimdall/v8/httpclient"
)

// basicAuthClient is the "custom HTTP client" from Heimdall's README: it adds
// a login to every request, then hands the request to a normal http.Client.
type basicAuthClient struct {
	client *http.Client
}

func (c *basicAuthClient) Do(request *http.Request) (*http.Response, error) {
	request.SetBasicAuth("username", "passwd")
	return c.client.Do(request)
}

func get(label string, headers http.Header, url string) {
	client := httpclient.NewClient(httpclient.WithHTTPClient(&basicAuthClient{
		client: &http.Client{Timeout: time.Second},
	}))

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", label, r)
		}
	}()
	res, err := client.Get(url, headers)
	if err != nil {
		fmt.Printf("%s: error: %v\n", label, err)
		return
	}
	res.Body.Close()
	fmt.Printf("%s: %s\n", label, res.Status)
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _, ok := r.BasicAuth()
		fmt.Fprintf(w, "hello %s %v", user, ok)
	}))
	defer srv.Close()

	// The README's first example passes nil for the headers.
	get("Get(url, nil)", nil, srv.URL)
	get("Get(url, http.Header{})", http.Header{}, srv.URL)
}
