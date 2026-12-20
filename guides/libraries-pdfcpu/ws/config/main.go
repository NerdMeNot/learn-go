package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"example.com/pdfdemo/testpdf"
)

func main() {
	ctx := context.Background()
	conf := model.NewStatelessConfiguration()

	// A pretend config folder, so we can see what pdfcpu writes into it.
	home, err := os.MkdirTemp("", "config")
	check(err)
	defer os.RemoveAll(home)
	os.Setenv("XDG_CONFIG_HOME", home)

	book := filepath.Join(home, "book.pdf")
	check(testpdf.Make(book, "Book", 2))
	out := filepath.Join(home, "out.pdf")

	switch call := os.Args[1]; call {
	case "merge":
		check(api.MergeCreateFile(ctx, []string{book, book}, out, false, conf))
	case "merge-nil":
		check(api.MergeCreateFile(ctx, []string{book, book}, out, false, nil))
	case "pagecount":
		f, err := os.Open(book)
		check(err)
		_, err = api.PageCount(ctx, f, conf)
		check(err)
	case "pagecountfile":
		_, err := api.PageCountFile(ctx, book)
		check(err)
	}

	fmt.Print(os.Args[1], ": created")
	found := false
	filepath.WalkDir(filepath.Join(home, "pdfcpu"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(home, path)
			fmt.Print(" ", rel)
			found = true
		}
		return nil
	})
	if !found {
		fmt.Print(" nothing")
	}
	fmt.Println()
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
