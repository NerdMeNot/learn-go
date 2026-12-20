// Two ways a gRPC client fails before any call reaches the server: no transport
// credentials, and a target without a scheme, which grpc.NewClient resolves with DNS.
package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"example.com/rpc/gen/greetv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

type server struct {
	greetv1.UnimplementedGreetServiceServer
}

func main() {
	lis := bufconn.Listen(1 << 20)
	s := grpc.NewServer()
	greetv1.RegisterGreetServiceServer(s, server{})
	go s.Serve(lis)
	defer s.Stop()
	dialer := grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return lis.DialContext(ctx)
	})

	// 1. No credentials option at all.
	_, err := grpc.NewClient("passthrough:///bufnet", dialer)
	fmt.Println("no credentials:", err)

	// 2. "bufnet" with no scheme: NewClient's default resolver is dns.
	conn, err := grpc.NewClient("bufnet", dialer, grpc.WithTransportCredentials(insecure.NewCredentials()))
	fmt.Println("NewClient(\"bufnet\") error:", err)
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err = greetv1.NewGreetServiceClient(conn).Greet(ctx, &greetv1.GreetRequest{Name: "Ada"})
	fmt.Println("first call:", err)

	// 3. The unimplemented method from the embedded struct.
	ok, _ := grpc.NewClient("passthrough:///bufnet", dialer, grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer ok.Close()
	_, err = greetv1.NewGreetServiceClient(ok).Greet(ctx, &greetv1.GreetRequest{Name: "Ada"})
	fmt.Println("unimplemented:", err)
}
