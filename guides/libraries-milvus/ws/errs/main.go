package main

import (
	"context"
	"fmt"
	"time"

	"example.com/milvus/fake"
	"github.com/milvus-io/milvus/client/v3/entity"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

func main() {
	srv, addr, stop := fake.Start()
	defer stop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cli, err := milvusclient.New(ctx, &milvusclient.ClientConfig{Address: addr})
	if err != nil {
		panic(err)
	}
	defer cli.Close(ctx)

	// 1. The stand-in says that building the index failed.
	srv.IndexFails = true
	err = cli.CreateCollection(ctx, milvusclient.SimpleCreateCollectionOptions("notes", 3))
	fmt.Println("CreateCollection returned:", err)
	fmt.Println("calls so far:", srv.Calls("ClientHeartbeat", "Connect"))
	fmt.Println()

	// 2. The stand-in answers a search with a response the client can't read.
	srv.BadSearch = true
	q := []entity.Vector{entity.FloatVector{1, 0, 0}}
	results, err := cli.Search(ctx, milvusclient.NewSearchOption("notes", 3, q))
	fmt.Println("Search returned error:", err)
	fmt.Println("but results[0].Err is:", results[0].Err)
}
