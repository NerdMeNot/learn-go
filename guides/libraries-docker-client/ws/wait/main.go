package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"

	"example.com/dockerdemo/internal/fakedaemon"
)

func main() {
	// A stand-in daemon for a container whose process exits with status 3.
	daemon := fakedaemon.New("1.45", map[string]http.HandlerFunc{
		"POST /containers/job/wait": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(container.WaitResponse{StatusCode: 3})
		},
	})
	defer daemon.Close()

	apiClient, err := client.New(client.WithHost(daemon.Host()))
	if err != nil {
		panic(err)
	}
	defer apiClient.Close()

	wait := apiClient.ContainerWait(context.Background(), "job", client.ContainerWaitOptions{})
	select {
	case err := <-wait.Error:
		fmt.Println("the wait failed:", err)
	case res := <-wait.Result:
		fmt.Println("the wait finished, error channel quiet")
		fmt.Println("exit status:", res.StatusCode)
	}
}
