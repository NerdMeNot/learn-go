package main

import (
	"context"
	"fmt"
	"time"

	"github.com/moby/moby/client"
)

func main() {
	// No stand-in here: this is the real client, in a place with no Docker.
	apiClient, err := client.New(client.FromEnv)
	fmt.Println("New returned error:", err)
	fmt.Println("it will talk to:", apiClient.DaemonHost())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = apiClient.ContainerList(ctx, client.ContainerListOptions{})
	fmt.Println("ContainerList error:", err)
	fmt.Println("client.IsErrConnectionFailed:", client.IsErrConnectionFailed(err))
}
