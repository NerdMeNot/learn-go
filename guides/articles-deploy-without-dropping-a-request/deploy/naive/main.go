package main

import (
	"log"
	"net"
	"net/http"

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
	log.Fatal(http.Serve(ln, nil))
}
