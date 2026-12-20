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

	go func() { // a client, with a request in flight when the signal arrives
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			fmt.Println("client:", err)
			return
		}
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("client got:", string(body))
	}()

	go func() {
		<-ctx.Done()
		srv.Shutdown(context.Background()) // waits for the request in flight
	}()

	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		fmt.Println("serve:", err)
	}
	fmt.Println("server stopped")
}
