package main

import (
	"context"
	"fmt"

	"github.com/weaviate/weaviate-go-client/v6"
	"github.com/weaviate/weaviate-go-client/v6/collections"
	"github.com/weaviate/weaviate-go-client/v6/data"
	"github.com/weaviate/weaviate-go-client/v6/modules/selfprovided"
	"github.com/weaviate/weaviate-go-client/v6/query"
	"github.com/weaviate/weaviate-go-client/v6/types"
)

func main() {
	ctx := context.Background()

	c, err := weaviate.NewLocal(ctx)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	c.Collections.Delete(ctx, "Pasta")
	pasta, err := c.Collections.Create(ctx, collections.Collection{
		Name:       "Pasta",
		Properties: []collections.Property{{Name: "n", DataType: collections.DataTypeInt}},
		Vectors:    map[string]collections.VectorConfig{"default": {Vectorizer: selfprovided.Vectorizer}},
	})
	if err != nil {
		panic(err)
	}
	for i := 1; i <= 25; i++ {
		_, err := pasta.Data.Insert(ctx, &data.Object{
			Properties: map[string]any{"n": i},
			Vectors:    []types.Vector{{Name: "default", Single: []float32{1, 0, 0, 0}}},
		})
		if err != nil {
			panic(err)
		}
	}

	stored, _ := pasta.Count(ctx)
	fmt.Println("stored:", stored)

	for _, limit := range []int{0, 5, 25} {
		res, err := pasta.Query.NearVector(ctx, query.NearVector{
			Target: types.Vector{Name: "default", Single: []float32{1, 0, 0, 0}},
			Limit:  limit,
		})
		if err != nil {
			panic(err)
		}
		fmt.Printf("Limit: %-2d came back with %d\n", limit, len(res.Objects))
	}
}
