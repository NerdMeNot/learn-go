package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// try downloads one blob from a server that always answers with status,
// and reports how many requests that took.
func try(label string, status int, opts *azblob.ClientOptions) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(status)
	}))
	defer srv.Close()

	client, err := azblob.NewClientWithNoCredential(srv.URL+"/devstoreaccount1", opts)
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	_, err = client.DownloadStream(context.Background(), "reports", "hello.txt", nil)
	took := time.Since(start)

	var respErr *azcore.ResponseError
	if !errors.As(err, &respErr) {
		log.Fatal(err)
	}
	fmt.Printf("%s\n  server saw %d request(s)\n  gave up after 7 to 12 seconds? %v\n  the error says HTTP %d\n\n",
		label, requests.Load(), took > 7*time.Second && took < 12*time.Second, respErr.StatusCode)
}

func main() {
	try("server says 404, default settings", http.StatusNotFound, nil)
	try("server says 503, default settings", http.StatusServiceUnavailable, nil)

	quick := &azblob.ClientOptions{ClientOptions: policy.ClientOptions{
		Retry: policy.RetryOptions{MaxRetries: 1, RetryDelay: 10 * time.Millisecond},
	}}
	try("server says 503, MaxRetries 1", http.StatusServiceUnavailable, quick)
}
