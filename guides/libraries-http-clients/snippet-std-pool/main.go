// How many TCP connections a client opens. Two rounds of 10 requests at once,
// counted by the server: with the default Transport, which keeps 2 idle
// connections per host, and with MaxIdleConnsPerHost raised to 10. Then 10
// requests in a row whose bodies are closed without being read, with a 64 KiB
// body and with a 1 MiB one.
package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var opened atomic.Int64
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		size := 64 << 10
		if r.URL.Path == "/big" {
			size = 1 << 20
		} else {
			time.Sleep(50 * time.Millisecond) // so the 10 requests overlap
		}
		fmt.Fprint(w, strings.Repeat("x", size))
	}))
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			opened.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()

	rounds := func(name string, tr *http.Transport) {
		opened.Store(0)
		c := &http.Client{Transport: tr}
		for round := 1; round <= 2; round++ {
			var wg sync.WaitGroup
			for range 10 {
				wg.Go(func() {
					resp, err := c.Get(srv.URL)
					if err != nil {
						panic(err)
					}
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				})
			}
			wg.Wait()
		}
		fmt.Printf("%-28s 20 requests, connections opened: %d\n", name, opened.Load())
		tr.CloseIdleConnections()
	}
	rounds("MaxIdleConnsPerHost=2:", http.DefaultTransport.(*http.Transport).Clone())
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = 10
	rounds("MaxIdleConnsPerHost=10:", tr)

	for _, path := range []string{"/", "/big"} {
		opened.Store(0)
		c := &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()}
		for range 10 {
			resp, err := c.Get(srv.URL + path)
			if err != nil {
				panic(err)
			}
			resp.Body.Close() // closed without reading the body
		}
		fmt.Printf("%-28s 10 requests, connections opened: %d\n", "unread, "+map[string]string{"/": "64 KiB:", "/big": "1 MiB:"}[path], opened.Load())
	}
}
