package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"cloud.google.com/go/storage"
)

func main() {
	// A stand-in for Cloud Storage that refuses every request, as if the
	// service account were not allowed to write to the bucket.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("server saw:", r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"error":{"code":403,"message":"caller does not have storage.objects.create access"}}`)
	}))
	defer srv.Close()
	os.Setenv("STORAGE_EMULATOR_HOST", srv.URL)

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		fmt.Println("NewClient:", err)
		return
	}
	defer client.Close()

	w := client.Bucket("receipts").Object("2026/12/18.txt").NewWriter(ctx)
	n, err := w.Write([]byte("total: 12.50\n"))
	fmt.Println("Write:", n, "bytes, error:", err)
	err = w.Close()
	fmt.Println("Close error:", strings.TrimSpace(fmt.Sprint(err)))
}
