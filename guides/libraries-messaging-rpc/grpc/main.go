// The greeter over gRPC: a server and a client in one program, connected through
// bufconn, an in-memory listener, so no port is opened. One unary call, one
// server-streaming call, an error with a status code and a deadline.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"example.com/rpc/gen/greetv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type server struct {
	greetv1.UnimplementedGreetServiceServer
}

func (server) Greet(ctx context.Context, req *greetv1.GreetRequest) (*greetv1.GreetResponse, error) {
	switch req.GetName() {
	case "":
		return nil, status.Error(codes.InvalidArgument, "name is required")
	case "slow":
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return &greetv1.GreetResponse{Greeting: "Hello, " + req.GetName()}, nil
}

func (server) Countdown(req *greetv1.CountdownRequest, stream grpc.ServerStreamingServer[greetv1.CountdownResponse]) error {
	for n := req.GetFrom(); n > 0; n-- {
		if err := stream.Send(&greetv1.CountdownResponse{N: n}); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	lis := bufconn.Listen(1 << 20)
	s := grpc.NewServer()
	greetv1.RegisterGreetServiceServer(s, server{})
	go s.Serve(lis)
	defer s.Stop()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	client := greetv1.NewGreetServiceClient(conn)
	ctx := context.Background()

	resp, err := client.Greet(ctx, &greetv1.GreetRequest{Name: "Ada"})
	fmt.Println("Greet(Ada):", resp.GetGreeting(), err)

	_, err = client.Greet(ctx, &greetv1.GreetRequest{})
	fmt.Println("Greet(\"\"):", err)
	fmt.Println("  code:", status.Code(err))

	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	_, err = client.Greet(short, &greetv1.GreetRequest{Name: "slow"})
	// The code is always DeadlineExceeded; the text after it depends on which side
	// noticed first, so only the code is printed.
	fmt.Println("Greet(slow) with a 50ms deadline:", status.Code(err))

	stream, err := client.Countdown(ctx, &greetv1.CountdownRequest{From: 3})
	if err != nil {
		panic(err)
	}
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			fmt.Println("stream: done")
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Println("stream:", msg.GetN())
	}
}
