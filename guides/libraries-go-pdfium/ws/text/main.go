package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"

	"example.com/pdfdemo/sample"
)

func main() {
	pool, err := webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	pdfium, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.Close()

	data := sample.Invoice()
	doc, err := pdfium.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: 0}}

	// Plain text: split it into lines the way you would any other text.
	plain, err := pdfium.GetPageText(&requests.GetPageText{Page: page})
	if err != nil {
		log.Fatal(err)
	}
	for _, line := range strings.Split(plain.Text, "\n") {
		fmt.Printf("%q\n", line)
	}

	// Structured text: every run of text comes with its position on the page.
	fmt.Println()
	structured, err := pdfium.GetPageTextStructured(&requests.GetPageTextStructured{
		Page: page,
		Mode: requests.GetPageTextStructuredModeRects,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range structured.Rects {
		fmt.Printf("%-14q left=%3.0f top=%3.0f\n", r.Text, r.PointPosition.Left, r.PointPosition.Top)
	}
}
