package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
)

func main() {
	var shuttingDown atomic.Bool // safe to set and read from any goroutine
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if shuttingDown.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	status := func() int {
		resp, err := http.Get(srv.URL + "/readyz")
		if err != nil {
			return 0
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	fmt.Println("/readyz before SIGTERM:", status())
	var wg sync.WaitGroup
	wg.Go(func() { shuttingDown.Store(true) }) // "SIGTERM arrived"
	wg.Wait()
	fmt.Println("/readyz after SIGTERM: ", status())
}
