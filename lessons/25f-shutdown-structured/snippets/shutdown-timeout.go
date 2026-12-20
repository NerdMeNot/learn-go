package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	started := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(2 * time.Second) // longer than the shutdown budget
		fmt.Fprint(w, "too late")
	})}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go srv.Serve(ln)

	clientErr := make(chan error, 1)
	go func() {
		_, err := http.Get("http://" + ln.Addr().String())
		clientErr <- err
	}()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := srv.Shutdown(ctx)
	fmt.Println("Shutdown:", err)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("Close:", srv.Close()) // out of time: cut the remaining connections
	}
	err = <-clientErr
	fmt.Println("the client's request failed with EOF:", errors.Is(err, io.EOF))
}
