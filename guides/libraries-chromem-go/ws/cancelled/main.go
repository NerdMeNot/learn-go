package main

import (
	"context"
	"fmt"

	"github.com/philippgille/chromem-go"
)

// embed gives every text the same two numbers. This program is about contexts, not meaning.
func embed(_ context.Context, _ string) ([]float32, error) {
	return []float32{1, 0}, nil
}

func main() {
	c, err := chromem.NewDB().CreateCollection("notes", nil, embed)
	if err != nil {
		panic(err)
	}
	for _, id := range []string{"a", "b", "c"} {
		if err := c.AddDocument(context.Background(), chromem.Document{ID: id, Content: "note " + id}); err != nil {
			panic(err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the caller gave up, or the request timed out

	res, err := c.Query(ctx, "note", 3, nil, nil)
	fmt.Printf("Query with a cancelled context: %d results, err: %v\n", len(res), err)

	other, err := chromem.NewDB().CreateCollection("more", nil, embed)
	if err != nil {
		panic(err)
	}
	docs := []chromem.Document{{ID: "x", Content: "note x"}, {ID: "y", Content: "note y"}}
	err = other.AddDocuments(ctx, docs, 2)
	fmt.Printf("AddDocuments with a cancelled context: err: %v, documents added: %d\n", err, other.Count())
}
