package main

import (
	"fmt"

	"github.com/blevesearch/bleve/v2"
)

type Article struct {
	Title string `json:"title"`
}

func main() {
	index, err := bleve.NewMemOnly(bleve.NewIndexMapping())
	if err != nil {
		panic(err)
	}
	for i := 1; i <= 25; i++ {
		if err := index.Index(fmt.Sprintf("a%02d", i), Article{fmt.Sprintf("Release notes, part %d", i)}); err != nil {
			panic(err)
		}
	}

	query := bleve.NewMatchQuery("release")

	req := bleve.NewSearchRequest(query)
	res, err := index.Search(req)
	if err != nil {
		panic(err)
	}
	fmt.Println("default request: total", res.Total, "hits", len(res.Hits), "size", req.Size)

	// NewSearchRequestOptions(query, size, from, explain): the third page of ten.
	page := bleve.NewSearchRequestOptions(query, 10, 20, false)
	res, err = index.Search(page)
	if err != nil {
		panic(err)
	}
	fmt.Println("third page:      total", res.Total, "hits", len(res.Hits))
}
