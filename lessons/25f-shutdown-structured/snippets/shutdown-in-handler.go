package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	srv := &http.Server{}
	result := make(chan error, 1)
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// An admin endpoint that stops the server: Shutdown waits for
		// active requests to finish, and this request is one of them.
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		result <- srv.Shutdown(ctx)
		fmt.Fprint(w, "bye")
	})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go srv.Serve(ln)

	resp, err := http.Get("http://" + ln.Addr().String() + "/quit")
	if err == nil {
		b, _ := io.ReadAll(resp.Body)
		fmt.Println("client got:", string(b))
	}
	fmt.Println("Shutdown inside the handler:", <-result)
}
