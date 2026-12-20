package main

import (
	"fmt"
	"log"

	"example.com/gotenbergdemo/gb"
	"example.com/gotenbergdemo/mkpdf"
)

func main() {
	report := mkpdf.Make("Report, page 1", "Report, page 2", "Report, page 3")
	annex := mkpdf.Make("Annex, page 1")

	merged, err := gb.Post("/forms/pdf/merge", nil,
		gb.File{Name: "report.pdf", Data: report},
		gb.File{Name: "annex.pdf", Data: annex},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("merge:", merged.Status, merged.Header.Get("Content-Type"), merged.Header.Get("Content-Disposition"))

	info, err := gb.Post("/forms/pdf/info", nil, gb.File{Name: "merged.pdf", Data: merged.Body})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("info: ", info.Status, string(info.Body))
}
