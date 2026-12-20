// "GET /" is a prefix pattern: it matches every GET that no other pattern matches.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "home page")
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "exactly /")
	})
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "book ", r.PathValue("id"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for _, path := range []string{"/", "/books/1", "/authors", "/favicon.ico", "/books/1/reviews"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("%-18s %d %s\n", path, resp.StatusCode, body)
	}
}
