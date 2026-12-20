package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Scaled down for this page: Kubernetes gives 30s by default; here the whole
// shutdown has 1s, and the "endpoint removal" delay is 100ms.
const (
	grace          = 1 * time.Second
	readinessDelay = 100 * time.Millisecond
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	// The application: a queue with one worker, and an HTTP server.
	jobs := make(chan string, 16)
	var workers sync.WaitGroup
	workers.Go(func() {
		for j := range jobs {
			time.Sleep(150 * time.Millisecond) // e.g. sending an email
			_ = j
		}
	})
	var notReady atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if notReady.Load() {
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
		}
	})
	mux.HandleFunc("POST /order", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond) // a slow request, in flight at SIGTERM
		jobs <- "confirmation email"
		fmt.Fprint(w, "order saved")
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	url := "http://" + ln.Addr().String()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	reply := make(chan string, 1)
	go func() {
		resp, err := http.Post(url+"/order", "text/plain", nil)
		if err != nil {
			reply <- err.Error()
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		reply <- string(b)
	}()
	time.Sleep(50 * time.Millisecond)
	syscall.Kill(os.Getpid(), syscall.SIGTERM) // the kubelet, at t=0

	<-ctx.Done()
	fmt.Println("got:", context.Cause(ctx))
	stop() // a second SIGTERM now kills the process at once

	// One budget for the whole shutdown, a little less than the grace period.
	budget, cancel := context.WithTimeout(context.Background(), grace-200*time.Millisecond)
	defer cancel()

	// 1. Fail readiness, and keep serving while the endpoint is removed.
	notReady.Store(true)
	resp, err := http.Get(url + "/readyz")
	if err == nil {
		resp.Body.Close()
		fmt.Println("1. /readyz now answers", resp.StatusCode)
	}
	time.Sleep(readinessDelay)

	// 2. Stop the server: no new connections; wait for requests in flight.
	err = srv.Shutdown(budget)
	fmt.Println("2. HTTP server shut down:", err, "| Serve returned:", <-served)
	fmt.Println("   the request in flight got:", <-reply)

	// 3. No handler can submit any more: close the queue and drain it.
	close(jobs)
	drained := make(chan struct{})
	go func() { workers.Wait(); close(drained) }()
	select {
	case <-drained:
		fmt.Println("3. workers drained the queue")
	case <-budget.Done():
		fmt.Println("3. workers still busy:", budget.Err())
	}

	// 4. Last: things everything else used (a database pool, a log flush).
	fmt.Println("4. closing the database")
	fmt.Println("finished inside the budget:", budget.Err() == nil)
}
