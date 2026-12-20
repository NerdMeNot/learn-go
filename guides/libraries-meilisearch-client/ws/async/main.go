package main

import (
	"context"
	"fmt"
	"log"

	"github.com/meilisearch/meilisearch-go"
)

func main() {
	ctx := context.Background()
	client := meilisearch.New("http://127.0.0.1:7700")
	books := client.Index("books")

	task, err := books.AddDocuments(ctx, []map[string]any{
		{"id": 1, "title": "The Go Programming Language"},
		{"id": 2, "title": "Learning Go"},
	}, nil)
	fmt.Println("add:    ", task.Status, err)

	res, err := books.Search(ctx, "go", &meilisearch.SearchRequest{})
	fmt.Println("search: ", res, err)

	if _, err := client.WaitForTask(ctx, task.TaskUID, 0); err != nil {
		log.Fatal(err)
	}

	res, err = books.Search(ctx, "go", &meilisearch.SearchRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("later:  ", res.EstimatedTotalHits, "hits")
}
