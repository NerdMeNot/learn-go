package main

import (
	"context"
	"fmt"

	"example.com/weaviatedemo/toy"
	"github.com/google/uuid"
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

	c.Collections.Delete(ctx, "Shelf")
	shelf, err := c.Collections.Create(ctx, collections.Collection{
		Name: "Shelf",
		Properties: []collections.Property{
			{Name: "title", DataType: collections.DataTypeText},
			{Name: "minutes", DataType: collections.DataTypeInt},
		},
		Vectors: map[string]collections.VectorConfig{"default": {Vectorizer: selfprovided.Vectorizer}},
	})
	if err != nil {
		panic(err)
	}

	vec := func(text string) types.Vector { return types.Vector{Name: "default", Single: toy.Embed(text)} }

	var first uuid.UUID
	for i, r := range toy.Recipes[:3] {
		res, err := shelf.Data.Insert(ctx, &data.Object{
			Properties: map[string]any{"title": r.Title, "minutes": r.Minutes},
			Vectors:    []types.Vector{vec(r.Title + " " + r.Text)},
		})
		if err != nil {
			panic(err)
		}
		if i == 0 {
			first = res.UUIDs[0]
		}
	}

	// stored is what Count says; findable is what a search can reach.
	report := func(label string) {
		stored, _ := shelf.Count(ctx)
		res, err := shelf.Query.NearVector(ctx, query.NearVector{Target: vec("spaghetti"), Limit: 10})
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-34s stored %d, found by a search %d\n", label, stored, len(res.Objects))
	}

	report("at the start:")

	err = shelf.Data.Update(ctx, data.Object{UUID: &first, Properties: map[string]any{"minutes": 25}})
	if err != nil {
		panic(err)
	}
	report("after Update (new minutes):")

	err = shelf.Data.Replace(ctx, data.Object{UUID: &first, Properties: map[string]any{"title": "Spaghetti aglio e olio", "minutes": 25}})
	if err != nil {
		panic(err)
	}
	report("after Replace, no vector given:")

	err = shelf.Data.Replace(ctx, data.Object{
		UUID:       &first,
		Properties: map[string]any{"title": "Spaghetti aglio e olio", "minutes": 25},
		Vectors:    []types.Vector{vec("spaghetti")},
	})
	if err != nil {
		panic(err)
	}
	report("after Replace, vector given again:")
}
