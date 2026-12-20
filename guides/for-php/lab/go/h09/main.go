package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
)

var hits = map[string]int{}

func handler(w http.ResponseWriter, r *http.Request) {
	hits[r.URL.Path]++ // each request runs on its own goroutine
	fmt.Fprintln(w, "ok")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	var wg sync.WaitGroup
	for range 20 { // twenty requests at once
		wg.Go(func() {
			resp, err := http.Get(srv.URL + "/home")
			if err != nil {
				return
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		})
	}
	wg.Wait()
	fmt.Println("hits:", hits["/home"])
}
