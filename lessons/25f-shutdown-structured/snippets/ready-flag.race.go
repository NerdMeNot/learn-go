package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
)

func main() {
	shuttingDown := false // set by the signal goroutine, read by handlers
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if shuttingDown {
			w.WriteHeader(http.StatusServiceUnavailable) // tell the load balancer to stop sending
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	var wg sync.WaitGroup
	wg.Go(func() { shuttingDown = true }) // "SIGTERM arrived"
	resp, err := http.Get(srv.URL + "/readyz")
	if err == nil {
		resp.Body.Close()
	}
	wg.Wait()
	fmt.Println("done")
}
