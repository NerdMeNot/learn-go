package main

import (
	"context"
	"fmt"

	"example.com/chromemdemo/toy"
	"github.com/philippgille/chromem-go"
)

func show(name string, embed chromem.EmbeddingFunc) {
	ctx := context.Background()
	c, err := chromem.NewDB().CreateCollection(name, nil, embed)
	if err != nil {
		panic(err)
	}
	for _, d := range toy.FAQ {
		if err := c.AddDocument(ctx, chromem.Document{ID: d.ID, Content: d.Text}); err != nil {
			panic(err)
		}
	}
	res, err := c.Query(ctx, "a refund for my parcel", 3, nil, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(name)
	for _, r := range res {
		fmt.Printf("  %-9s %.2f\n", r.ID, r.Similarity)
	}
}

func main() {
	show("normalized", toy.Embed)
	show("raw counts", toy.Raw)
}
