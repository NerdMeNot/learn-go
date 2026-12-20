package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/meilisearch/meilisearch-go"
)

func main() {
	var calls atomic.Int32
	busy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Printf("  server saw %s %s %s\n", r.Method, r.URL.Path, body)
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer busy.Close()

	docs := []map[string]any{{"id": 1, "name": "Rex"}}
	try := func(label string, opts ...meilisearch.Option) {
		calls.Store(0)
		start := time.Now()
		client := meilisearch.New(busy.URL, opts...)
		_, err := client.Index("pets").AddDocuments(context.Background(), docs, nil)
		fmt.Printf("%s: %d requests in %v\n  %v\n", label, calls.Load(), time.Since(start).Round(time.Second), err)
	}

	try("defaults")
	try("DisableRetries", meilisearch.DisableRetries())
}
