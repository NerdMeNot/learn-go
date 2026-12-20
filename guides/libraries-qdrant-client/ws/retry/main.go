package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// This is a stand-in, not Qdrant: a gRPC server that answers "unavailable" to
// the first two ListCollections calls and then answers properly.
type flaky struct {
	qdrant.UnimplementedCollectionsServer
	calls atomic.Int32
}

func (f *flaky) List(context.Context, *qdrant.ListCollectionsRequest) (*qdrant.ListCollectionsResponse, error) {
	if f.calls.Add(1) <= 2 {
		return nil, status.Error(codes.Unavailable, "restarting")
	}
	return &qdrant.ListCollectionsResponse{
		Collections: []*qdrant.CollectionDescription{{Name: "help"}},
	}, nil
}

func try(label string, retries *qdrant.RetryConfig) {
	f := &flaky{}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer()
	qdrant.RegisterCollectionsServer(srv, f)
	go srv.Serve(lis)
	defer srv.Stop()

	client, err := qdrant.NewClient(&qdrant.Config{
		Host:                   "127.0.0.1",
		Port:                   lis.Addr().(*net.TCPAddr).Port,
		SkipCompatibilityCheck: true,
		RetryConfig:            retries,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	names, err := client.ListCollections(context.Background())
	fmt.Printf("%s: %v, %v (the server was called %d times)\n", label, names, err, f.calls.Load())
}

func main() {
	try("default config", nil)
	try("MaxRetries: 3 ", &qdrant.RetryConfig{MaxRetries: 3, BaseBackoff: 10 * time.Millisecond})
}
