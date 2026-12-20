// The context given to Config.Client is kept and used for every later token request.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	"golang.org/x/oauth2/clientcredentials"
)

func main() {
	var tokenReqs atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		tokenReqs.Add(1)
		w.Header().Set("Content-Type", "application/json")
		// A short-lived token: 5 seconds.
		json.NewEncoder(w).Encode(map[string]any{"access_token": "at-123", "token_type": "Bearer", "expires_in": 5})
	})
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hello") })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cc := clientcredentials.Config{ClientID: "reports", ClientSecret: "s3cret", TokenURL: srv.URL + "/token"}

	// Built inside a request handler with the request's context, then kept.
	reqCtx, cancel := context.WithCancel(context.Background())
	client := cc.Client(reqCtx)
	for range 3 {
		resp, err := client.Get(srv.URL + "/api")
		if err != nil {
			panic(err)
		}
		resp.Body.Close()
	}
	fmt.Println("3 API calls, token requests:", tokenReqs.Load())

	cancel() // the request that built the client has finished
	_, err := client.Get(srv.URL + "/api")
	// (The test server's address changes on every run, so it is shown as <server>.)
	fmt.Println("after the context ends:", strings.ReplaceAll(err.Error(), srv.URL, "<server>"))

	// The fix: a client built once, from a context that lives as long as the program.
	client = cc.Client(context.Background())
	resp, err := client.Get(srv.URL + "/api")
	fmt.Println("long-lived context:", resp.Status, err)
}
