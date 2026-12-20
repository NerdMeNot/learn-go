package main

import (
	"encoding/json"
	"fmt"
	"log"

	"example.com/gotenbergdemo/gb"
	"example.com/gotenbergdemo/mkpdf"
)

func main() {
	// Sent in this order.
	uploads := []gb.File{
		{Name: "report.pdf", Data: mkpdf.Make("Report 1", "Report 2", "Report 3")},
		{Name: "annex.pdf", Data: mkpdf.Make("Annex")},
		{Name: "10-end.pdf", Data: mkpdf.Make("The end")},
		{Name: "2-start.pdf", Data: mkpdf.Make("The start")},
	}
	for _, f := range uploads {
		fmt.Println("sent:", f.Name)
	}

	// fileBookmarks adds one bookmark per PDF, at its first page.
	merged, err := gb.Post("/forms/pdf/merge", map[string]string{"fileBookmarks": "{}"}, uploads...)
	if err != nil {
		log.Fatal(err)
	}

	// The bookmarks route answers JSON, keyed by file name.
	marks, err := gb.Post("/forms/pdf/bookmarks", nil, gb.File{Name: "merged.pdf", Data: merged.Body})
	if err != nil {
		log.Fatal(err)
	}
	var answer map[string][]struct {
		Title      string `json:"title"`
		PageNumber int    `json:"pageNumber"`
	}
	if err := json.Unmarshal(marks.Body, &answer); err != nil {
		log.Fatal(err)
	}
	for _, b := range answer["merged.pdf"] {
		fmt.Printf("page %d starts: %s\n", b.PageNumber, b.Title)
	}
}
