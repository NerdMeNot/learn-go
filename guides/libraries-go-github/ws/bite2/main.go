package main

import (
	"context"
	"fmt"
	"log"

	"github.com/google/go-github/v93/github"

	"example.com/gh/fakegh"
)

func main() {
	srv := fakegh.New() // acme has 45 repositories
	defer srv.Close()

	baseURL := srv.URL + "/"
	client, err := github.NewClient(github.WithURLs(&baseURL, nil))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	repos, resp, err := client.Repositories.ListByOrg(ctx, "acme", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ListByOrg: %d repositories, next page is %d\n", len(repos), resp.NextPage)

	all := 0
	for _, err := range client.Repositories.ListByOrgIter(ctx, "acme", nil) {
		if err != nil {
			log.Fatal(err)
		}
		all++
	}
	fmt.Printf("ListByOrgIter: %d repositories\n", all)
}
