package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		syscall.Kill(os.Getpid(), syscall.SIGTERM) // a deploy starts while this request runs
		time.Sleep(200 * time.Millisecond)
		fmt.Fprint(w, "your order is saved")
	})}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")

	clientDone := make(chan struct{})
	go func() {
		defer close(clientDone)
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			fmt.Println("client:", err)
			return
		}
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("client got:", string(body))
	}()

	shutdownDone := make(chan error, 1)
	go func() {
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdownDone <- srv.Shutdown(timeout)
	}()

	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		fmt.Println("serve:", err)
	}
	// Serve returns as soon as Shutdown starts: wait for Shutdown itself.
	if err := <-shutdownDone; err != nil {
		fmt.Println("shutdown:", err)
	}
	<-clientDone // (only so this demo prints the client's line before exiting)
	fmt.Println("server stopped")
}
