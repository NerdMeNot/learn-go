package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"

	"example.com/deploy/app"
	"golang.org/x/sys/unix"
)

func main() {
	app.Start()

	lc := net.ListenConfig{
		// Runs after the socket is created and before it's bound to the port.
		Control: func(network, address string, c syscall.RawConn) error {
			var err error
			c.Control(func(fd uintptr) {
				err = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1)
			})
			return err
		},
	}
	ln, err := lc.Listen(context.Background(), "tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	app.Ready()

	http.HandleFunc("POST /buy", app.Buy)
	srv := &http.Server{}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		<-ctx.Done()
		log.Println("got SIGTERM. finishing the requests I have...")
		srv.Shutdown(context.Background())
		log.Println("all finished. bye!")
	}()

	log.Println(srv.Serve(ln))
	<-finished
}
