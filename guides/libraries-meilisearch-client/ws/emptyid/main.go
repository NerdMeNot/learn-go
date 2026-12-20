package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/meilisearch/meilisearch-go"
)

const host = "http://127.0.0.1:7700"

func count(ctx context.Context, client meilisearch.ServiceManager) int64 {
	var out meilisearch.DocumentsResult
	err := client.Index("pets").GetDocuments(ctx, &meilisearch.DocumentsQuery{}, &out)
	if err != nil {
		log.Fatal(err)
	}
	return out.Total
}

func main() {
	ctx := context.Background()
	client := meilisearch.New(host)
	pets := client.Index("pets")

	task, err := pets.AddDocuments(ctx, []map[string]any{
		{"id": "a", "name": "Rex"},
		{"id": "b", "name": "Tiger"},
		{"id": "c", "name": "Bubbles"},
	}, nil)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := client.WaitForTask(ctx, task.TaskUID, 0); err != nil {
		log.Fatal(err)
	}
	fmt.Println("documents:", count(ctx, client))

	_, err = pets.DeleteDocument(ctx, "", nil)
	fmt.Println("client:   ", err)
	fmt.Println("documents:", count(ctx, client))

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, host+"/indexes/pets/documents/", nil)
	if err != nil {
		log.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var raw meilisearch.TaskInfo
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		log.Fatal(err)
	}
	fmt.Println("raw HTTP: ", resp.Status, raw.Type)
	if _, err := client.WaitForTask(ctx, raw.TaskUID, 0); err != nil {
		log.Fatal(err)
	}
	fmt.Println("documents:", count(ctx, client))
}
