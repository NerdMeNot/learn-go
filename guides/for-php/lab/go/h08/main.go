package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

// A package-level variable lives as long as the server process: every request sees it.
var hits = map[string]int{}

func handler(w http.ResponseWriter, r *http.Request) {
	hits[r.URL.Path]++
	fmt.Fprintf(w, "%s seen %d times\n", r.URL.Path, hits[r.URL.Path])
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()
	for range 3 {
		resp, err := http.Get(srv.URL + "/home")
		if err != nil {
			fmt.Println(err)
			return
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Print(string(body))
	}
}
