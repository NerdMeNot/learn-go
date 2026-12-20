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
	"github.com/weaviate/weaviate-go-client/v6/query/filter"
	"github.com/weaviate/weaviate-go-client/v6/types"
)

// vec wraps the toy embedding the way Weaviate wants it: a vector with a name.
func vec(text string) types.Vector {
	return types.Vector{Name: "default", Single: toy.Embed(text)}
}

func main() {
	ctx := context.Background()

	c, err := weaviate.NewLocal(ctx)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	recipes, err := c.Collections.Create(ctx, collections.Collection{
		Name: "recipes",
		Properties: []collections.Property{
			{Name: "title", DataType: collections.DataTypeText},
			{Name: "text", DataType: collections.DataTypeText},
			{Name: "minutes", DataType: collections.DataTypeInt},
		},
		// We bring our own vectors, so Weaviate has nothing to vectorize.
		Vectors: map[string]collections.VectorConfig{
			"default": {Vectorizer: selfprovided.Vectorizer},
		},
	})
	if err != nil {
		panic(err)
	}

	for _, r := range toy.Recipes {
		_, err := recipes.Data.Insert(ctx, &data.Object{
			Properties: data.MustEncode(&r),
			Vectors:    []types.Vector{vec(r.Title + " " + r.Text)},
		})
		if err != nil {
			panic(err)
		}
	}
	n, _ := recipes.Count(ctx)
	fmt.Println("objects stored:", n)

	all, _ := c.Collections.List(ctx)
	for _, col := range all {
		fmt.Printf("asked for %q, the server calls it %q\n", "recipes", col.Name)
	}

	// Keywords: does any recipe contain the word?
	kw, err := recipes.Query.BM25(ctx, query.BM25{Query: "linguine", Limit: 2})
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nkeyword search for %q: %d results\n", "linguine", len(kw.Objects))

	show := func(label string, f filter.Expr, q string) {
		res, err := recipes.Query.NearVector(ctx, query.NearVector{
			Target:         vec(q),
			Limit:          2,
			Filter:         f,
			ReturnMetadata: query.ReturnMetadata{Distance: true},
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(label)
		for _, o := range res.Objects {
			fmt.Printf("  %-24v %3v min  distance %.3f\n", o.Properties["title"], o.Properties["minutes"], *o.Metadata.Distance)
		}
	}
	show("\nby meaning, "+`"linguine"`+":", nil, "linguine")
	show("\nby meaning, "+`"something warming"`+":", nil, "something warming")
	show("\nthe same, but only recipes of 30 minutes or less:", filter.Cond{
		Target: "minutes", Operator: filter.LessThanEqual, Value: 30,
	}, "something warming")
}
