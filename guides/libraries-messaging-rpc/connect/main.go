// The greeter with Connect v2: the service is registered on a connect.Server and
// mounted on an ordinary http.ServeMux, served here by httptest. The same server
// answers a Connect client, a plain HTTP POST with a JSON body, and a client
// speaking the gRPC protocol.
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

type server struct{}

func (server) Greet(ctx context.Context, req *greetv1.GreetRequest) (*greetv1.GreetResponse, error) {
	info, _ := connect.CallInfoForServerContext(ctx)
	fmt.Printf("  (server: Greet over %s, %s)\n", info.Protocol, info.Codec)
	if req.GetName() == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, "name is required")
	}
	return &greetv1.GreetResponse{Greeting: "Hello, " + req.GetName()}, nil
}

func (server) Countdown(ctx context.Context, req *greetv1.CountdownRequest, stream greetv1connect.GreetServiceCountdownServerStream) error {
	for n := req.GetFrom(); n > 0; n-- {
		if err := stream.Send(&greetv1.CountdownResponse{N: n}); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	rpc := connect.NewServer()
	greetv1connect.RegisterGreetServiceHandler(rpc, server{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	// HTTP/1.1 and unencrypted HTTP/2 (h2c) on one port, with net/http only.
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.Protocols = new(http.Protocols)
	srv.Config.Protocols.SetHTTP1(true)
	srv.Config.Protocols.SetUnencryptedHTTP2(true)
	srv.Start()
	defer srv.Close()
	ctx := context.Background()

	// 1. A Connect client (the Connect protocol, over HTTP/1.1).
	client := greetv1connect.NewGreetServiceClient(
		connect.NewClient(connecthttp.NewTransport(http.DefaultClient, srv.URL)))
	resp, err := client.Greet(ctx, &greetv1.GreetRequest{Name: "Ada"})
	fmt.Println("Connect Greet(Ada):", resp.GetGreeting(), err)
	_, err = client.Greet(ctx, &greetv1.GreetRequest{})
	fmt.Println("Connect Greet(\"\"):", err, "| code:", connect.CodeOf(err))

	stream, err := client.Countdown(ctx, &greetv1.CountdownRequest{From: 3})
	if err != nil {
		panic(err)
	}
	for {
		msg, err := stream.Receive()
		if errors.Is(err, io.EOF) {
			fmt.Println("stream: done")
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Println("stream:", msg.GetN())
	}

	// 2. No generated code at all: POST JSON, as curl would.
	for _, body := range []string{`{"name":"Grace"}`, `{}`} {
		r, err := http.Post(srv.URL+"/greet.v1.GreetService/Greet", "application/json", bytes.NewBufferString(body))
		if err != nil {
			panic(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		fmt.Printf("POST %s -> %d %s\n", body, r.StatusCode, b)
	}

	// 3. The gRPC protocol: it needs HTTP/2, here h2c.
	h2c := &http.Client{Transport: &http.Transport{Protocols: new(http.Protocols)}}
	h2c.Transport.(*http.Transport).Protocols.SetUnencryptedHTTP2(true)
	grpcClient := greetv1connect.NewGreetServiceClient(
		connect.NewClient(connecthttp.NewTransport(h2c, srv.URL, connecthttp.WithGRPC())))
	resp, err = grpcClient.Greet(ctx, &greetv1.GreetRequest{Name: "Linus"})
	fmt.Println("gRPC Greet(Linus):", resp.GetGreeting(), err)
}
