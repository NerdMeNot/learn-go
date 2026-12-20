package main

import (
	"fmt"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/keyword"
	"github.com/blevesearch/bleve/v2/mapping"
)

type Order struct {
	Code  string `json:"code"`
	Notes string `json:"notes"`
}

var orders = []Order{
	{"ORD-1042", "two chairs"},
	{"ORD-1043", "one desk"},
	{"2026-12-18", "delivery run"},
	{"v2.6.4", "release candidate"},
}

func find(index bleve.Index, field, text string) []string {
	q := bleve.NewMatchQuery(text)
	q.SetField(field)
	res, err := index.Search(bleve.NewSearchRequest(q))
	if err != nil {
		panic(err)
	}
	out := []string{}
	for _, h := range res.Hits {
		out = append(out, h.ID)
	}
	return out
}

func main() {
	plain := bleve.NewIndexMapping()

	exact := bleve.NewIndexMapping()
	code := bleve.NewTextFieldMapping()
	code.Analyzer = keyword.Name
	exact.DefaultMapping.AddFieldMappingsAt("code", code)

	for _, c := range []struct {
		name string
		m    *mapping.IndexMappingImpl
	}{{"default mapping", plain}, {"code as keyword", exact}} {
		index, err := bleve.NewMemOnly(c.m)
		if err != nil {
			panic(err)
		}
		for i, o := range orders {
			if err := index.Index(fmt.Sprint(i+1), o); err != nil {
				panic(err)
			}
		}
		fmt.Println(c.name)
		for _, text := range []string{"ORD-1042", "ORD-9999", "2026-12-18", "v2.6.4"} {
			fmt.Printf("  code %-10s -> %v\n", text, find(index, "code", text))
		}
	}
}
