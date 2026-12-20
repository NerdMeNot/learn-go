package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"example.com/chromemdemo/toy"
	"github.com/philippgille/chromem-go"
)

func main() {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "chromem")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	// First "run" of the program: create a database that saves as it goes.
	db, err := chromem.NewPersistentDB(dir, false)
	if err != nil {
		panic(err)
	}
	faq, err := db.CreateCollection("faq", nil, toy.Embed)
	if err != nil {
		panic(err)
	}
	var docs []chromem.Document
	for _, d := range toy.FAQ {
		docs = append(docs, chromem.Document{ID: d.ID, Content: d.Text})
	}
	if err := faq.AddDocuments(ctx, docs, runtime.NumCPU()); err != nil {
		panic(err)
	}

	// What is on disk now?
	var files []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			files = append(files, rel)
		}
		return nil
	})
	fmt.Println("files on disk:", len(files))
	for _, f := range files {
		fmt.Println(" ", f)
	}

	// Second "run": open the same folder with a brand new DB value. The embedding
	// function was not saved, so we hand it over again.
	again, err := chromem.NewPersistentDB(dir, false)
	if err != nil {
		panic(err)
	}
	faq = again.GetCollection("faq", toy.Embed)
	fmt.Println("documents after reopening:", faq.Count())

	res, err := faq.Query(ctx, "where is my package?", 1, nil, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("best match:", res[0].ID)
}
