package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"example.com/og/docs/api"
)

func get(url string) (string, string) {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("GET", resp.Request.URL.Path, "->", resp.StatusCode, resp.Header.Get("Content-Type"), len(body), "bytes")
	return string(body), resp.Header.Get("Content-Type")
}

func main() {
	// No operations are implemented here, because only the docs are being looked at.
	srv, err := api.NewServer(api.UnimplementedHandler{}, api.WithDocs("/docs"))
	if err != nil {
		panic(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	page, _ := get(ts.URL + "/docs/")
	for _, line := range strings.Split(page, "\n") {
		if strings.Contains(line, "src=") || strings.Contains(line, "href=") {
			fmt.Println("  |", strings.TrimSpace(line))
		}
	}

	spec, _ := get(ts.URL + "/docs/openapi.yaml")
	for _, line := range strings.SplitN(spec, "\n", 6)[:5] {
		fmt.Println("  |", line)
	}

	get(ts.URL + "/docs/openapi.json")
	get(ts.URL + "/docs/swagger-ui-bundle.js")
	get(ts.URL + "/docs")
}
