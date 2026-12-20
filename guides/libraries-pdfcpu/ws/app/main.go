package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

	"example.com/pdfdemo/testpdf"
)

func main() {
	ctx := context.Background()
	conf := model.NewStatelessConfiguration()

	dir, err := os.MkdirTemp("", "pdfs")
	check(err)
	defer os.RemoveAll(dir)
	at := func(name string) string { return filepath.Join(dir, name) }

	// Three PDFs to work on: 1 page, 3 pages and 2 pages.
	check(testpdf.Make(at("cover.pdf"), "Cover", 1))
	check(testpdf.Make(at("chapters.pdf"), "Chapters", 3))
	check(testpdf.Make(at("appendix.pdf"), "Appendix", 2))

	// Merge them into one.
	in := []string{at("cover.pdf"), at("chapters.pdf"), at("appendix.pdf")}
	check(api.MergeCreateFile(ctx, in, at("book.pdf"), false, conf))
	fmt.Println("book.pdf:", pages(ctx, at("book.pdf"), conf), "pages")

	marks, err := api.ListBookmarksFile(ctx, at("book.pdf"), conf)
	check(err)
	fmt.Println("bookmarks:", marks)

	// Split it into files of two pages each.
	parts := at("parts")
	check(os.Mkdir(parts, 0o755))
	check(api.SplitFile(ctx, at("book.pdf"), parts, 2, conf))
	files, err := os.ReadDir(parts)
	check(err)
	for _, f := range files {
		fmt.Println("split:", f.Name())
	}

	// Stamp DRAFT across every page of a new copy.
	wm, err := api.TextWatermark(ctx, "DRAFT", "points:48, rot:45, col:1 0 0", true, false, types.POINTS, conf)
	check(err)
	check(api.AddWatermarksFile(ctx, at("book.pdf"), at("draft.pdf"), nil, wm, conf))
	stamped, err := api.HasWatermarksFile(ctx, at("draft.pdf"), conf)
	check(err)
	fmt.Println("draft.pdf has a stamp:", stamped)

	// Lock the stamped copy with a password.
	locked := model.NewStatelessConfiguration()
	locked.UserPW, locked.OwnerPW = "open-sesame", "boss"
	check(api.EncryptFile(ctx, at("draft.pdf"), at("locked.pdf"), locked))

	f, err := os.Open(at("locked.pdf"))
	check(err)
	defer f.Close()
	_, err = api.PageCount(ctx, f, conf)
	fmt.Println("no password:", err)
	n, err := api.PageCount(ctx, f, locked)
	check(err)
	fmt.Println("with password:", n, "pages")
}

func pages(ctx context.Context, path string, conf *model.Configuration) int {
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	n, err := api.PageCount(ctx, f, conf)
	check(err)
	return n
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
