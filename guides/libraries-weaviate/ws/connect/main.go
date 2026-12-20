package main

import (
	"context"
	"fmt"
	"time"

	"github.com/weaviate/weaviate-go-client/v6"
	"github.com/weaviate/weaviate-go-client/v6/query"
	"github.com/weaviate/weaviate-go-client/v6/types"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Nothing is listening on gRPC port 50099. The server is on 8080 and 50051.
	c, err := weaviate.NewLocal(ctx, weaviate.WithGRPCPort("50099"))
	fmt.Println("NewLocal, gRPC port wrong:        ", err)
	if err != nil {
		return
	}
	defer c.Close()

	exists, err := c.Collections.Exists(ctx, "Recipes")
	fmt.Println("Exists (goes over HTTP):          ", exists, err)

	_, err = c.Collections.Use("Recipes").Query.NearVector(ctx, query.NearVector{
		Target: types.Vector{Name: "default", Single: []float32{1, 0, 0, 0}},
		Limit:  1,
	})
	fmt.Println("NearVector (goes over gRPC):      ", err)

	// And with nothing listening on the HTTP port?
	c2, err := weaviate.NewLocal(ctx, weaviate.WithHTTPPort("8099"))
	fmt.Println("NewLocal, HTTP port wrong:        ", err)
	if err != nil {
		return
	}
	defer c2.Close()
	_, err = c2.Collections.Exists(ctx, "Recipes")
	fmt.Println("Exists:                           ", err)
}
