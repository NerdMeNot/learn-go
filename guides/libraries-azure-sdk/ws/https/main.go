package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// fakeCredential hands out a made-up token, so no Azure sign-in is needed.
type fakeCredential struct{}

func (fakeCredential) GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
	return azcore.AccessToken{Token: "not-a-real-token", ExpiresOn: time.Now().Add(time.Hour)}, nil
}

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		fmt.Printf("  server got Authorization header starting with %q\n", strings.Fields(auth + " ")[0])
		w.WriteHeader(http.StatusNotFound)
	})
	download := func(label string, srvURL string, opts *azblob.ClientOptions) {
		fmt.Println(label)
		client, err := azblob.NewClient(srvURL+"/devstoreaccount1", fakeCredential{}, opts)
		if err != nil {
			log.Fatal(err)
		}
		_, err = client.DownloadStream(context.Background(), "reports", "hello.txt", nil)
		msg := err.Error()
		if i := strings.IndexByte(msg, '\n'); i >= 0 {
			msg = msg[:i]
		}
		fmt.Printf("  error: %s\n\n", msg)
	}

	plain := httptest.NewServer(handler)
	defer plain.Close()
	download("1. a token credential and an http:// address", plain.URL, nil)

	download("2. the same, with InsecureAllowCredentialWithHTTP turned on", plain.URL,
		&azblob.ClientOptions{ClientOptions: policy.ClientOptions{InsecureAllowCredentialWithHTTP: true}})

	secure := httptest.NewTLSServer(handler)
	defer secure.Close()
	download("3. the same, over https (the test server's certificate trusted)", secure.URL,
		&azblob.ClientOptions{ClientOptions: policy.ClientOptions{Transport: secure.Client()}})
}
