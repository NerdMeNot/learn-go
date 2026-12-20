package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func hello(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	fmt.Fprintf(w, "hello, %s\n", name)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", hello)

	srv := httptest.NewServer(mux) // a real server on a free port
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	for _, path := range []string{"/hello/ana", "/bye"} {
		resp, err := client.Get(srv.URL + path)
		if err != nil {
			fmt.Println("request failed:", err)
			return
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Println("reading failed:", err)
			return
		}
		fmt.Printf("%s -> %d %q\n", path, resp.StatusCode, body)
	}
}
