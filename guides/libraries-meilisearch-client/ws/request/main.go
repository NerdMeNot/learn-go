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
	fruit := client.Index("fruit")

	task, err := fruit.AddDocuments(ctx, []map[string]any{
		{"id": 1, "name": "apple"},
		{"id": 2, "name": "banana"},
		{"id": 3, "name": "cherry"},
	}, nil)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := client.WaitForTask(ctx, task.TaskUID, 0); err != nil {
		log.Fatal(err)
	}

	_, err = fruit.Search(ctx, "apple", nil)
	fmt.Println("nil request:", err)

	req := &meilisearch.SearchRequest{Limit: 10}
	for _, q := range []string{"banana", ""} {
		res, err := fruit.Search(ctx, q, req)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("search %-8q found %d, request now has Query %q\n", q, len(res.Hits), req.Query)
	}
}
