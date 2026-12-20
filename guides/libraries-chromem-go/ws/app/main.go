package main

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"unicode"

	"example.com/chromemdemo/toy"
	"github.com/philippgille/chromem-go"
)

func words(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		set[w] = true
	}
	return set
}

func main() {
	ctx := context.Background()

	db := chromem.NewDB()
	faq, err := db.CreateCollection("faq", nil, toy.Embed)
	if err != nil {
		panic(err)
	}

	var docs []chromem.Document
	for _, d := range toy.FAQ {
		docs = append(docs, chromem.Document{ID: d.ID, Content: d.Text, Metadata: map[string]string{"team": d.Team}})
	}
	if err := faq.AddDocuments(ctx, docs, runtime.NumCPU()); err != nil {
		panic(err)
	}

	for _, q := range []string{
		"reimbursement for a broken item",
		"my credentials stopped working",
		"where is my package?",
		"how do I unsubscribe?",
	} {
		res, err := faq.Query(ctx, q, 1, nil, nil)
		if err != nil {
			panic(err)
		}
		best := res[0]

		// What a plain word search would have said.
		var shared []string
		for w := range words(q) {
			if words(best.Content)[w] {
				shared = append(shared, w)
			}
		}

		fmt.Printf("%q\n", q)
		fmt.Printf("  best match: %s (similarity %.2f)\n", best.ID, best.Similarity)
		fmt.Printf("  words shared with it: %d\n", len(shared))
	}
}
