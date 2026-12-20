package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/weaviate/weaviate-go-client/v6"
	"github.com/weaviate/weaviate-go-client/v6/collections"
	"github.com/weaviate/weaviate-go-client/v6/data"
	"github.com/weaviate/weaviate-go-client/v6/modules/selfprovided"
	"github.com/weaviate/weaviate-go-client/v6/types"
)

func main() {
	ctx := context.Background()

	c, err := weaviate.NewLocal(ctx)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	c.Collections.Delete(ctx, "Notes")
	notes, err := c.Collections.Create(ctx, collections.Collection{
		Name:       "Notes",
		Properties: []collections.Property{{Name: "title", DataType: collections.DataTypeText}},
		Vectors:    map[string]collections.VectorConfig{"default": {Vectorizer: selfprovided.Vectorizer}},
	})
	if err != nil {
		panic(err)
	}

	try := func(label string, v types.Vector) {
		_, err := notes.Data.Insert(ctx, &data.Object{
			Properties: map[string]any{"title": label},
			Vectors:    []types.Vector{v},
		})
		fmt.Printf("%s\n  the error says: %v\n", label, err)

		// The reason is not in the message. It is in the error's own field.
		var failed data.InsertError
		if errors.As(err, &failed) {
			for _, reason := range failed.Errors {
				fmt.Printf("  inside it:      %s\n", reason)
			}
		}
	}

	try("a vector with no name", types.Vector{Single: []float32{1, 0, 0, 0}})
	try("a named vector, 4 numbers", types.Vector{Name: "default", Single: []float32{1, 0, 0, 0}})
	try("a named vector, 5 numbers", types.Vector{Name: "default", Single: []float32{1, 0, 0, 0, 0}})

	n, _ := notes.Count(ctx)
	fmt.Println("\nobjects stored:", n)
}
