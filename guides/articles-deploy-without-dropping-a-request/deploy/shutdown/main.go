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
	go func() {
		<-ctx.Done()
		log.Println("got SIGTERM. finishing the requests I have...")
		srv.Shutdown(context.Background())
		log.Println("all finished. bye!")
	}()

	log.Println(srv.Serve(ln))
}
