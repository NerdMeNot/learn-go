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

	issues, _, err := client.Issues.ListByRepo(context.Background(), "acme", "widgets", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("ListByRepo returned", len(issues), "issues")

	genuine := 0
	for _, issue := range issues {
		kind := "issue"
		if issue.IsPullRequest() {
			kind = "pull request"
		} else {
			genuine++
		}
		fmt.Printf("  #%d %-12s %s\n", issue.GetNumber(), kind, issue.GetTitle())
	}
	fmt.Println("actual issues:", genuine)
}
