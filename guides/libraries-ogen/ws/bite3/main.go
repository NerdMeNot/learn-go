package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"example.com/og/bite3/api"
)

type handler struct{}

func (handler) Loose(ctx context.Context, req *api.Loose) error {
	fmt.Printf("  loose handler: title=%q done set=%v\n", req.Title, req.Done.IsSet())
	return nil
}

func (handler) Strict(ctx context.Context, req *api.Strict) error {
	fmt.Printf("  strict handler: title=%q done set=%v\n", req.Title, req.Done.IsSet())
	return nil
}

func main() {
	srv, err := api.NewServer(handler{})
	if err != nil {
		panic(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// "dnoe" is a typo for "done".
	for _, path := range []string{"/loose", "/strict"} {
		resp, err := http.Post(ts.URL+path, "application/json", strings.NewReader(`{"title": "milk", "dnoe": true}`))
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Println(path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
}
