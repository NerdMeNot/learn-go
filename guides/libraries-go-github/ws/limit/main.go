package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/google/go-github/v93/github"

	"example.com/gh/fakegh"
)

func main() {
	srv := fakegh.New() // acme/busy always answers 403, 0 requests remaining
	defer srv.Close()

	baseURL := srv.URL + "/"
	client, err := github.NewClient(github.WithURLs(&baseURL, nil))
	if err != nil {
		log.Fatal(err)
	}

	for call := 1; call <= 3; call++ {
		_, resp, err := client.Repositories.Get(context.Background(), "acme", "busy")
		var limited *github.RateLimitError
		if !errors.As(err, &limited) {
			log.Fatalf("call %d: expected a RateLimitError, got %v", call, err)
		}
		fmt.Printf("call %d: status %d, %d of %d left; requests that reached the server: %d\n",
			call, resp.StatusCode, limited.Rate.Remaining, limited.Rate.Limit, srv.Hits())
	}
}
