package main

import (
	"fmt"
	"log"
	"strings"

	"example.com/gotenbergdemo/gb"
	"example.com/gotenbergdemo/mkpdf"
)

func main() {
	files := []gb.File{
		{Name: "1-report.pdf", Data: mkpdf.Make("Report 1", "Report 2")},
		{Name: "2-annex.pdf", Data: mkpdf.Make("Annex")},
	}

	// Two stages, run in the order they are listed: merge, then set the title.
	stages := `[{"op": "merge"}, {"op": "set-metadata", "title": "Annual report", "author": "Finance"}]`
	piped, err := gb.Post("/forms/pdf/pipe", map[string]string{"stages": stages}, files...)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pipe:    ", piped.Status, piped.Header.Get("Content-Type"))

	meta, err := gb.Post("/forms/pdf/metadata", nil, gb.File{Name: "out.pdf", Data: piped.Body})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("metadata:", meta.Status, strings.TrimSpace(string(meta.Body)))

	// The same field on a route that does one thing.
	one, err := gb.Post("/forms/pdf/merge", map[string]string{"stages": stages}, files...)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("merge:   ", one.Status, strings.TrimSpace(string(one.Body)))
}
