package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"example.com/og/bite4/api"
)

type handler struct{}

func (handler) Health(ctx context.Context) error { return nil }

func main() {
	srv, err := api.NewServer(handler{})
	if err != nil {
		panic(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/pets", "application/json", strings.NewReader(`{"name": "Rex"}`))
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("POST /pets: %d %q\n", resp.StatusCode, string(body))
}
