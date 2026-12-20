package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"sync"
	"syscall"
	"time"
)

func main() {
	var arrived sync.WaitGroup
	arrived.Add(3)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived.Done()
		time.Sleep(200 * time.Millisecond) // three slow requests
		fmt.Fprintf(w, "done %s", r.URL.Path)
	})}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	url := "http://" + ln.Addr().String()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	var mu sync.Mutex
	var replies []string
	var clients sync.WaitGroup
	for _, path := range []string{"/a", "/b", "/c"} {
		clients.Go(func() {
			resp, err := http.Get(url + path)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			mu.Lock()
			replies = append(replies, string(b))
			mu.Unlock()
		})
	}
	arrived.Wait() // all three are inside the handler

	shutdown := make(chan error, 1)
	start := time.Now()
	go func() { shutdown <- srv.Shutdown(context.Background()) }()

	time.Sleep(50 * time.Millisecond) // Shutdown has closed the listener by now
	_, err := http.Get(url + "/late")
	fmt.Println("a new request during Shutdown is refused:", errors.Is(err, syscall.ECONNREFUSED))

	fmt.Println("Serve returned at once:", <-served)
	fmt.Println("Shutdown returned:", <-shutdown)
	fmt.Println("Shutdown waited for the handlers:", time.Since(start) >= 150*time.Millisecond)
	clients.Wait()
	slices.Sort(replies)
	fmt.Println("replies:", replies)
}
