package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/meilisearch/meilisearch-go"
)

func main() {
	ctx := context.Background()
	client := meilisearch.New("http://127.0.0.1:7700")
	orders := client.Index("orders")

	task, err := orders.AddDocuments(ctx, []map[string]any{
		{"order_id": 1, "customer_id": 7, "total": 30},
	}, nil)
	fmt.Println("add:  ", task.Status, err)

	done, err := client.WaitForTask(ctx, task.TaskUID, 0)
	fmt.Println("wait: ", done.Status, err)
	fmt.Println("why:  ", done.Error.Code, "-", done.Error.Message)

	_, err = orders.Search(ctx, "7", &meilisearch.SearchRequest{Filter: "total > 10"})
	fmt.Println("find: ", err)
	var apiErr *meilisearch.Error
	if errors.As(err, &apiErr) {
		fmt.Println("code: ", apiErr.StatusCode, apiErr.APIError.Code)
	}
}
