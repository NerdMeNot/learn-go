package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
)

// Counter is the shared state, with the lock that guards it beside it.
type Counter struct {
	mu   sync.Mutex
	hits map[string]int
}

func (c *Counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	c.hits[r.URL.Path]++
	c.mu.Unlock()
	fmt.Fprintln(w, "ok")
}

func main() {
	c := &Counter{hits: map[string]int{}}
	srv := httptest.NewServer(c)
	defer srv.Close()

	var wg sync.WaitGroup
	for range 20 {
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
	c.mu.Lock()
	fmt.Println("hits:", c.hits["/home"])
	c.mu.Unlock()
}
