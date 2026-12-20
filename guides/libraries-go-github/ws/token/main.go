package main

import (
	"fmt"
	"os"

	"github.com/google/go-github/v93/github"
)

func main() {
	token := os.Getenv("GITHUB_TOKEN")
	fmt.Println("GITHUB_TOKEN is set:", token != "")

	// The obvious way: always pass the option.
	_, err := github.NewClient(github.WithAuthToken(token))
	fmt.Println("always passing it:", err)

	// Pass it only when there is one.
	var opts []github.ClientOptionsFunc
	if token != "" {
		opts = append(opts, github.WithAuthToken(token))
	}
	_, err = github.NewClient(opts...)
	fmt.Println("only when set:", err)
}
