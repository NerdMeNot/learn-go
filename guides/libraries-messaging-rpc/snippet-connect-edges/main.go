// Three Connect answers that surprise: a POST without a JSON Content-Type, a
// plain Go error returned from a handler, and a streaming method the server does
// not implement.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"example.com/rpc/gen/greetv1"
	"example.com/rpc/gen/greetv1/greetv1connect"
)

type server struct {
	greetv1connect.UnimplementedGreetServiceHandler
}

func (server) Greet(ctx context.Context, req *greetv1.GreetRequest) (*greetv1.GreetResponse, error) {
	if req.GetName() == "db" {
		return nil, errors.New("lookup failed: password authentication failed for user app")
	}
	return &greetv1.GreetResponse{Greeting: "Hello, " + req.GetName()}, nil
}

func main() {
	rpc := connect.NewServer()
	greetv1connect.RegisterGreetServiceHandler(rpc, server{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx := context.Background()

	r, err := http.Post(srv.URL+"/greet.v1.GreetService/Greet", "text/plain", bytes.NewBufferString(`{"name":"Ada"}`))
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	fmt.Printf("POST as text/plain -> %d, body %q\nAccept-Post: %s\n", r.StatusCode, b, r.Header.Get("Accept-Post"))

	client := greetv1connect.NewGreetServiceClient(
		connect.NewClient(connecthttp.NewTransport(http.DefaultClient, srv.URL)))
	_, err = client.Greet(ctx, &greetv1.GreetRequest{Name: "db"})
	fmt.Println("plain error from the handler:", err, "| code:", connect.CodeOf(err))

	stream, err := client.Countdown(ctx, &greetv1.CountdownRequest{From: 3})
	fmt.Println("Countdown call:", err)
	_, err = stream.Receive()
	fmt.Println("Countdown first Receive:", err)
}
