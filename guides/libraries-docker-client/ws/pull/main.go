package main

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/moby/moby/client"

	"example.com/dockerdemo/internal/fakedaemon"
)

func main() {
	// A stand-in daemon whose pull starts fine and then fails part-way through.
	// The failure text is made up for this page.
	daemon := fakedaemon.New("1.45", map[string]http.HandlerFunc{
		"POST /images/create": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"status":"Pulling from library/nginx","id":"1.27"}`)
			fmt.Fprintln(w, `{"status":"Downloading","id":"a1b2c3d4e5f6","progressDetail":{"current":1048576,"total":4194304}}`)
			fmt.Fprintln(w, `{"errorDetail":{"message":"connection reset by peer"},"error":"connection reset by peer"}`)
		},
	})
	defer daemon.Close()

	apiClient, err := client.New(client.WithHost(daemon.Host()))
	if err != nil {
		panic(err)
	}
	defer apiClient.Close()
	ctx := context.Background()

	// The way the examples you find online do it: start the pull, drain the stream.
	pull, err := apiClient.ImagePull(ctx, "nginx:1.27", client.ImagePullOptions{})
	fmt.Println("ImagePull error:", err)
	_, err = io.Copy(io.Discard, pull)
	pull.Close()
	fmt.Println("draining the stream error:", err)

	// Wait reads the same stream and looks at what each message says.
	pull, err = apiClient.ImagePull(ctx, "nginx:1.27", client.ImagePullOptions{})
	if err != nil {
		panic(err)
	}
	fmt.Println("Wait error:", pull.Wait(ctx))
}
