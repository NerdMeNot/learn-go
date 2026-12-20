// A grpc-go client calling a Connect server: once over h2c (HTTP/2 without TLS),
// and once over an ordinary httptest server, which speaks HTTP/1.1 only. Then
// Connect's own client, asking for the gRPC protocol, over that HTTP/1.1 server.
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"example.com/rpc/gen/greetv1"
	"example.com/rpc/gen/greetv1/greetv1connect"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type server struct {
	greetv1connect.UnimplementedGreetServiceHandler
}

func (server) Greet(ctx context.Context, req *greetv1.GreetRequest) (*greetv1.GreetResponse, error) {
	return &greetv1.GreetResponse{Greeting: "Hello, " + req.GetName()}, nil
}

func call(name string, srv *httptest.Server) {
	conn, err := grpc.NewClient("passthrough:///"+strings.TrimPrefix(srv.URL, "http://"),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resp, err := greetv1.NewGreetServiceClient(conn).Greet(ctx, &greetv1.GreetRequest{Name: "Ada"})
	fmt.Printf("%s: %q %v\n", name, resp.GetGreeting(), err)
}

func main() {
	rpc := connect.NewServer()
	greetv1connect.RegisterGreetServiceHandler(rpc, server{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	h2c := httptest.NewUnstartedServer(mux)
	h2c.Config.Protocols = new(http.Protocols)
	h2c.Config.Protocols.SetHTTP1(true)
	h2c.Config.Protocols.SetUnencryptedHTTP2(true)
	h2c.Start()
	defer h2c.Close()
	call("grpc-go -> Connect over h2c", h2c)

	http1 := httptest.NewServer(mux)
	defer http1.Close()
	call("grpc-go -> Connect over HTTP/1.1", http1)

	c := greetv1connect.NewGreetServiceClient(
		connect.NewClient(connecthttp.NewTransport(http.DefaultClient, http1.URL, connecthttp.WithGRPC())))
	resp, err := c.Greet(context.Background(), &greetv1.GreetRequest{Name: "Ada"})
	fmt.Printf("connect-go WithGRPC -> Connect over HTTP/1.1: %q %v\n", resp.GetGreeting(), err)
}
