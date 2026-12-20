package main

import (
	"context"
	"fmt"

	"example.com/chromemdemo/toy"
	"github.com/philippgille/chromem-go"
)

func fresh() *chromem.Collection {
	c, err := chromem.NewDB().CreateCollection("faq", nil, toy.Embed)
	if err != nil {
		panic(err)
	}
	for _, d := range toy.FAQ {
		doc := chromem.Document{ID: d.ID, Content: d.Text, Metadata: map[string]string{"team": d.Team}}
		if err := c.AddDocument(context.Background(), doc); err != nil {
			panic(err)
		}
	}
	return c
}

func report(label string, c *chromem.Collection, err error) {
	_, gone := c.GetByID(context.Background(), "password")
	fmt.Printf("%-48s err: %v, documents left: %d, password still there: %t\n", label, err, c.Count(), gone == nil)
}

func main() {
	ctx := context.Background()

	c := fresh()
	err := c.Delete(ctx, nil, nil, "password")
	report("ids only, one id:", c, err)

	c = fresh()
	err = c.Delete(ctx, map[string]string{}, nil, "password")
	report("an empty where map, one id:", c, err)

	c = fresh()
	err = c.Delete(ctx, map[string]string{"team": "billing"}, nil, "password")
	report("where team=billing, and the id of a support doc:", c, err)
}
