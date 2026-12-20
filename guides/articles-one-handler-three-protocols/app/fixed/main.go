// The same service on :8082, logged by a Connect interceptor, which sees the error itself.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"example.com/users/gen/userv1connect"
	"example.com/users/users"
)

func logging(next connect.ServerFunc) connect.ServerFunc {
	return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
		err := next(ctx, spec, stream)

		if err != nil {
			fmt.Printf("%s  %v  ERROR\n", spec.Procedure, connect.CodeOf(err))
		} else {
			fmt.Printf("%s  ok\n", spec.Procedure)
		}
		return err
	}
}

func main() {
	rpc := connect.NewServer(logging)
	userv1connect.RegisterUserServiceHandler(rpc, users.Service{})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	server := &http.Server{Addr: ":8082", Handler: mux, Protocols: new(http.Protocols)}
	server.Protocols.SetHTTP1(true)
	server.Protocols.SetUnencryptedHTTP2(true)

	fmt.Println("listening on :8082")
	log.Fatal(server.ListenAndServe())
}
