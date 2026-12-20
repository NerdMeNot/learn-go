package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

// count makes 10 requests to a fresh server, handling each response with f,
// and reports how many TCP connections the server saw.
func count(f func(*http.Response)) (int32, int) {
	var conns atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", 1000))
	}))
	srv.Config.ConnState = func(c net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()
	client := srv.Client()
	before := runtime.NumGoroutine()
	for range 10 {
		resp, err := client.Get(srv.URL)
		if err != nil {
			panic(err)
		}
		f(resp)
	}
	time.Sleep(300 * time.Millisecond)
	return conns.Load(), runtime.NumGoroutine() - before
}

func main() {
	conns, goroutines := count(func(r *http.Response) {
		io.Copy(io.Discard, r.Body)
		r.Body.Close()
	})
	fmt.Printf("read and close: %2d connections, %2d goroutines left\n", conns, goroutines)
	conns, goroutines = count(func(r *http.Response) {})
	fmt.Printf("never closed:   %2d connections, %2d goroutines left\n", conns, goroutines)
}
