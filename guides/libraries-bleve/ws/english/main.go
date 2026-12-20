package main

import (
	"fmt"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/lang/en"
	"github.com/blevesearch/bleve/v2/mapping"
)

type Article struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func count(index bleve.Index, text string) uint64 {
	res, err := index.Search(bleve.NewSearchRequest(bleve.NewQueryStringQuery(text)))
	if err != nil {
		panic(err)
	}
	return res.Total
}

func main() {
	standard := bleve.NewIndexMapping()

	english := bleve.NewIndexMapping()
	english.DefaultAnalyzer = en.AnalyzerName

	docs := []Article{
		{"Running the server", "Start it with the command below and leave the window open."},
		{"Invoices", "Your invoices are emailed on the first of the month."},
	}
	maps := []struct {
		name string
		m    *mapping.IndexMappingImpl
	}{{"standard", standard}, {"english", english}}

	for _, mm := range maps {
		index, err := bleve.NewMemOnly(mm.m)
		if err != nil {
			panic(err)
		}
		for i, d := range docs {
			if err := index.Index(fmt.Sprint(i+1), d); err != nil {
				panic(err)
			}
		}
		fmt.Printf("%-8s run=%d running=%d invoice=%d invoices=%d email=%d\n", mm.name,
			count(index, "run"), count(index, "running"),
			count(index, "invoice"), count(index, "invoices"), count(index, "email"))
	}
}
