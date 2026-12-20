package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// demo sends two requests to the server at base and prints each answer.
func demo(base string) {
	for _, path := range []string{"/greet/1", "/greet/7"} {
		resp, err := http.Get(base + path)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("GET %s -> %d %s\n", path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
}
