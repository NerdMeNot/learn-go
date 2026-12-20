package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/blevesearch/bleve/v2"
)

type Article struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

var articles = []Article{
	{"Resetting your password", "Open settings and choose security. We email you a link to set a new one."},
	{"Running the server", "Start it with the command below and leave the window open."},
	{"The new editor", "The editor has a new look, and the shortcuts moved."},
	{"Changing your email address", "Go to settings, then profile. Your old address keeps working for a week."},
	{"Billing and invoices", "Invoices are emailed on the first of the month."},
}

func search(index bleve.Index, text string) {
	req := bleve.NewSearchRequest(bleve.NewQueryStringQuery(text))
	req.Fields = []string{"title"}
	res, err := index.Search(req)
	if err != nil {
		fmt.Printf("%q: %v\n", text, err)
		return
	}
	fmt.Printf("%q: %d found\n", text, res.Total)
	for _, hit := range res.Hits {
		fmt.Printf("  article %s  score %.3f  %s\n", hit.ID, hit.Score, hit.Fields["title"])
	}
}

func main() {
	dir, err := os.MkdirTemp("", "help")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "help.bleve")

	index, err := bleve.New(path, bleve.NewIndexMapping())
	if err != nil {
		panic(err)
	}
	for i, a := range articles {
		if err := index.Index(fmt.Sprint(i+1), a); err != nil {
			panic(err)
		}
	}

	search(index, "settings")
	search(index, "email")
	search(index, "running")
	search(index, "run")
	search(index, "the")

	// The index is a folder on disk. Close it, open it again, and it's all still there.
	if err := index.Close(); err != nil {
		panic(err)
	}
	again, err := bleve.Open(path)
	if err != nil {
		panic(err)
	}
	defer again.Close()
	n, _ := again.DocCount()
	fmt.Println("after reopening:", n, "articles")
	entries, _ := os.ReadDir(path)
	for _, e := range entries {
		fmt.Println("  in the folder:", e.Name())
	}
}
