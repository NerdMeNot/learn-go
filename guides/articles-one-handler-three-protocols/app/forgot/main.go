// The same server as main.go, on :8083, without the SetUnencryptedHTTP2 line.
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

	server := &http.Server{Addr: ":8083", Handler: mux}

	log.SetFlags(0)
	log.Println("listening on :8083")
	log.Fatal(server.ListenAndServe())
}
