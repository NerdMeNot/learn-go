package main

import (
	"context"
	"fmt"
	"log"

	"github.com/meilisearch/meilisearch-go"
)

type Movie struct {
	ID     int      `json:"id"`
	Title  string   `json:"title"`
	Genres []string `json:"genres"`
}

func main() {
	ctx := context.Background()
	client := meilisearch.New("http://127.0.0.1:7700")
	movies := client.Index("movies")

	task, err := movies.AddDocuments(ctx, []Movie{
		{1, "Carol", []string{"Romance", "Drama"}},
		{2, "Wonder Woman", []string{"Action", "Adventure"}},
		{3, "Life of Pi", []string{"Adventure", "Drama"}},
		{4, "Mad Max: Fury Road", []string{"Adventure", "Science Fiction"}},
		{5, "Moana", []string{"Fantasy", "Action"}},
		{6, "Philadelphia", []string{"Drama"}},
	}, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("task", task.TaskUID, "is", task.Status)

	done, err := client.WaitForTask(ctx, task.TaskUID, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("task", done.UID, "is", done.Status)

	for _, q := range []string{"philoudelphia", "adventure", "wonder"} {
		res, err := movies.Search(ctx, q, &meilisearch.SearchRequest{
			AttributesToHighlight: []string{"title"},
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%q: %d hits\n", q, res.EstimatedTotalHits)
		for _, hit := range res.Hits {
			var m Movie
			if err := hit.DecodeInto(&m); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("  %d %-20s %v\n", m.ID, m.Title, m.Genres)
		}
	}
}
