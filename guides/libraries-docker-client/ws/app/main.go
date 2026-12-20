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
	// A stand-in daemon that says it speaks API 1.45 and knows two containers.
	daemon := fakedaemon.New("1.45", map[string]http.HandlerFunc{
		"GET /containers/json": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]container.Summary{
				{ID: "3f1c0a9d2b7e", Names: []string{"/web"}, Image: "nginx:1.27", Status: "Up 3 minutes"},
				{ID: "9b42d7e01c5a", Names: []string{"/db"}, Image: "postgres:17", Status: "Exited (0) 2 hours ago"},
			})
		},
	})
	defer daemon.Close()

	// Against a real daemon you would write client.New(client.FromEnv).
	apiClient, err := client.New(client.WithHost(daemon.Host()))
	if err != nil {
		panic(err)
	}
	defer apiClient.Close()

	fmt.Println("after New: API version", apiClient.ClientVersion(), "and", len(daemon.Seen()), "requests sent")

	result, err := apiClient.ContainerList(context.Background(), client.ContainerListOptions{All: true})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%-14s %-6s %-12s %s\n", "ID", "NAME", "IMAGE", "STATUS")
	for _, ctr := range result.Items {
		fmt.Printf("%-14s %-6s %-12s %s\n", ctr.ID, ctr.Names[0], ctr.Image, ctr.Status)
	}

	fmt.Println("after the call: API version", apiClient.ClientVersion())
	fmt.Println("what the daemon received:")
	for _, req := range daemon.Seen() {
		fmt.Println("  " + req)
	}
}
