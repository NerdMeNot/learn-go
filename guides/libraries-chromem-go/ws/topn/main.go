package main

import (
	"context"
	"fmt"
	"runtime"

	"example.com/chromemdemo/toy"
	"github.com/philippgille/chromem-go"
)

func main() {
	ctx := context.Background()
	c, err := chromem.NewDB().CreateCollection("faq", nil, toy.Embed)
	if err != nil {
		panic(err)
	}
	var docs []chromem.Document
	for _, d := range toy.FAQ {
		docs = append(docs, chromem.Document{ID: d.ID, Content: d.Text, Metadata: map[string]string{"team": d.Team}})
	}
	if err := c.AddDocuments(ctx, docs, runtime.NumCPU()); err != nil {
		panic(err)
	}
	fmt.Println("documents:", c.Count())

	billing := map[string]string{"team": "billing"}

	res, err := c.Query(ctx, "reimbursement", 3, billing, nil)
	fmt.Printf("top 3 from the billing team: %d results, err: %v\n", len(res), err)

	_, err = c.Query(ctx, "reimbursement", 5, billing, nil)
	fmt.Printf("top 5 from the billing team: err: %v\n", err)

	_, err = c.Query(ctx, "reimbursement", 5, nil, nil)
	fmt.Printf("top 5 from everyone: err: %v\n", err)
}
