package main

import (
	"context"
	"fmt"

	"example.com/weaviatedemo/toy"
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

	c.Collections.Delete(ctx, "Cookbook")
	book, err := c.Collections.Create(ctx, collections.Collection{
		Name:       "Cookbook",
		Properties: []collections.Property{{Name: "title", DataType: collections.DataTypeText}},
		Vectors:    map[string]collections.VectorConfig{"default": {Vectorizer: selfprovided.Vectorizer}},
	})
	if err != nil {
		panic(err)
	}
	for _, r := range toy.Recipes {
		_, err := book.Data.Insert(ctx, &data.Object{
			Properties: map[string]any{"title": r.Title},
			Vectors:    []types.Vector{{Name: "default", Single: toy.Embed(r.Title + " " + r.Text)}},
		})
		if err != nil {
			panic(err)
		}
	}

	ask := func(label string, cutoff query.VectorSimilarity) {
		res, err := book.Query.NearVector(ctx, query.NearVector{
			Target:         types.Vector{Name: "default", Single: toy.Embed("something sweet")},
			Limit:          5,
			Similarity:     cutoff,
			ReturnMetadata: query.ReturnMetadata{Distance: true},
		})
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s: %d results\n", label, len(res.Objects))
		for _, o := range res.Objects {
			fmt.Printf("  %-24v distance %.3f\n", o.Properties["title"], *o.Metadata.Distance)
		}
	}

	ask(`"something sweet", limit 5`, query.VectorSimilarity{})
	fmt.Println()
	ask(`"something sweet", limit 5, distance at most 0.5`, query.Distance(0.5))
}
