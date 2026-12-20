package main

import (
	"fmt"

	"github.com/blevesearch/bleve/v2"
)

type Article struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func ids(res *bleve.SearchResult) []string {
	out := []string{}
	for _, h := range res.Hits {
		out = append(out, h.ID)
	}
	return out
}

func main() {
	index, err := bleve.NewMemOnly(bleve.NewIndexMapping())
	if err != nil {
		panic(err)
	}
	docs := []Article{
		{"Billing and invoices", "Invoices are emailed on the first of the month."},
		{"Resetting your password", "Open settings and choose security."},
		{"Running the server", "Start it and leave the window open."},
	}
	for i, d := range docs {
		if err := index.Index(fmt.Sprint(i+1), d); err != nil {
			panic(err)
		}
	}

	for _, typed := range []string{`"password`, `billing: invoices`, `settings -security`, `server`} {
		fmt.Printf("typed %s\n", typed)

		res, err := index.Search(bleve.NewSearchRequest(bleve.NewQueryStringQuery(typed)))
		if err != nil {
			fmt.Println("  query string:", err)
		} else {
			fmt.Println("  query string:", ids(res))
		}

		res, err = index.Search(bleve.NewSearchRequest(bleve.NewMatchQuery(typed)))
		if err != nil {
			fmt.Println("  match query: ", err)
		} else {
			fmt.Println("  match query: ", ids(res))
		}
	}
}
