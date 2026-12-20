package main

import (
	"fmt"
	"log"
	"time"

	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/single_threaded"

	"example.com/pdfdemo/sample"
)

func main() {
	start := time.Now()
	pool := single_threaded.Init(single_threaded.Config{})
	defer pool.Close()

	pdfium, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.Close()
	fmt.Println("engine ready after", time.Since(start).Round(time.Millisecond))

	data := sample.Invoice()
	doc, err := pdfium.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: 0}}
	text, err := pdfium.GetPageText(&requests.GetPageText{Page: page})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("page 1 text: %q\n", text.Text)
}
