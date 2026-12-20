package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/go-github/v93/github"

	"example.com/gh/fakegh"
)

func main() {
	// Stand-in for api.github.com (see fakegh), so this runs with no account.
	srv := fakegh.New()
	defer srv.Close()

	baseURL := srv.URL + "/"
	client, err := github.NewClient(
		github.WithURLs(&baseURL, nil),
		github.WithTimeout(10*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	for _, name := range []string{"widgets", "gadgets"} {
		repo, resp, err := client.Repositories.Get(ctx, "acme", name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %q, %s, %d stars, licence %q\n",
			repo.GetFullName(), repo.GetDescription(), repo.GetLanguage(),
			repo.GetStargazersCount(), repo.GetLicense().GetSPDXID())
		fmt.Printf("  requests left: %d of %d\n", resp.Rate.Remaining, resp.Rate.Limit)
	}

	count := 0
	for _, err := range client.Repositories.ListByOrgIter(ctx, "acme", nil) {
		if err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Printf("repositories in acme: %d (the server saw %d requests)\n", count, srv.Hits())
}
