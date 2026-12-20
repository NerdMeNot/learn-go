package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "item %s", r.PathValue("id"))
	})
	mux.HandleFunc("GET /items/new", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "the form for a new item") // more specific: wins over {id}
	})
	mux.HandleFunc("POST /items", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "created")
	})
	mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "file %s", r.PathValue("path"))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "home page only")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	requests := []struct{ method, path string }{
		{"GET", "/items/42"},
		{"GET", "/items/new"},
		{"POST", "/items"},
		{"DELETE", "/items/42"},
		{"GET", "/files/docs/a.txt"},
		{"GET", "/"},
		{"GET", "/nothing-here"},
	}
	for _, rq := range requests {
		req, _ := http.NewRequest(rq.method, srv.URL+rq.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println(err)
			return
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		allow := resp.Header.Get("Allow")
		fmt.Printf("%-6s %-18s %d %q %s\n", rq.method, rq.path, resp.StatusCode, body, allow)
	}
}
