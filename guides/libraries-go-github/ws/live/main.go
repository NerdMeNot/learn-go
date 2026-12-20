package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/go-github/v93/github"
)

func main() {
	// No token: this is one anonymous request to the real api.github.com.
	client, err := github.NewClient(github.WithTimeout(10 * time.Second))
	if err != nil {
		fmt.Println("client:", err)
		return
	}
	repo, _, err := client.Repositories.Get(context.Background(), "google", "go-github")

	var limited *github.RateLimitError
	switch {
	case errors.As(err, &limited):
		fmt.Printf("GitHub said no: rate limit exceeded (%d of %d left)\n", limited.Rate.Remaining, limited.Rate.Limit)
	case err != nil:
		fmt.Println("error:", err)
	default:
		fmt.Println(repo.GetFullName(), "on branch", repo.GetDefaultBranch())
		fmt.Println("licence:", repo.GetLicense().GetSPDXID(), " archived:", repo.GetArchived())
	}
}
