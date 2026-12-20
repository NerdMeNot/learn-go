package main

import (
	"context"
	"fmt"
	"log"

	"github.com/google/go-github/v93/github"

	"example.com/gh/fakegh"
)

func main() {
	srv := fakegh.New()
	defer srv.Close()

	baseURL := srv.URL + "/"
	client, err := github.NewClient(github.WithURLs(&baseURL, nil))
	if err != nil {
		log.Fatal(err)
	}

	// acme/gadgets has no description, so GitHub sends "description": null.
	repo, _, err := client.Repositories.Get(context.Background(), "acme", "gadgets")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("GetDescription: %q\n", repo.GetDescription())
	fmt.Println("Description:", *repo.Description)
}
