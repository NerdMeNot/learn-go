package main

import (
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"example.com/users/gen/userv1connect"
	"example.com/users/users"
)

func main() {
	rpc := connect.NewServer()
	userv1connect.RegisterUserServiceHandler(rpc, users.Service{})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	server := &http.Server{Addr: ":8080", Handler: mux, Protocols: new(http.Protocols)}
	server.Protocols.SetHTTP1(true)
	server.Protocols.SetUnencryptedHTTP2(true) // leave this line alone for now

	log.SetFlags(0)
	log.Println("listening on :8080")
	log.Fatal(server.ListenAndServe())
}
