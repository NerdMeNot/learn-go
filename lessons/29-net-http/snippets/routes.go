package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "all the tasks")
	})
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "task number %s", r.PathValue("id"))
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	ask := func(method, path string) {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println(err)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("%-6s %-9s %d %q\n", method, path, resp.StatusCode, body)
	}
	ask("GET", "/tasks")
	ask("GET", "/tasks/7")
	ask("DELETE", "/tasks/7")
	ask("GET", "/shopping")
}
