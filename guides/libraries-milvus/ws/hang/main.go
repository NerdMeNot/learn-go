package main

import (
	"context"
	"fmt"
	"time"

	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

func main() {
	// Nothing is listening on this port.
	cfg := &milvusclient.ClientConfig{Address: "127.0.0.1:19530"}

	// With a deadline, New gives up when it passes.
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	start := time.Now()
	_, err := milvusclient.New(ctx, cfg)
	fmt.Printf("with a 4s deadline: gave up after %s: %v\n", time.Since(start).Round(time.Second), err)

	// With a plain context.Background(), it doesn't. Let it try for 8 seconds.
	done := make(chan struct{})
	go func() {
		milvusclient.New(context.Background(), &milvusclient.ClientConfig{Address: "127.0.0.1:19530"})
		close(done)
	}()
	select {
	case <-done:
		fmt.Println("with context.Background(): returned")
	case <-time.After(8 * time.Second):
		fmt.Println("with context.Background(): still inside New after 8s")
	}
}
