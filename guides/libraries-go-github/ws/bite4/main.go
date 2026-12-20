package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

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
	ctx := context.Background()

	for try := 1; try <= 3; try++ {
		stats, resp, err := client.Repositories.ListContributorsStats(ctx, "acme", "widgets")
		if errors.As(err, new(*github.AcceptedError)) {
			fmt.Printf("try %d: status %d, %q\n", try, resp.StatusCode, err)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("try %d: status %d, %d contributors\n", try, resp.StatusCode, len(stats))
		for _, s := range stats {
			fmt.Printf("  %s: %d commits\n", s.GetAuthor().GetLogin(), s.GetTotal())
		}
		return
	}
}
