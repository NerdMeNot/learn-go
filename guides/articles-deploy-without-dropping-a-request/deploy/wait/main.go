package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"

	"example.com/deploy/app"
)

func main() {
	app.Start()

	ln, err := net.Listen("tcp", ":8080")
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
	<-finished // don't leave until Shutdown is done
}
