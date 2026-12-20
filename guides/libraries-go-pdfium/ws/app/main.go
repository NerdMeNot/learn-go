package main

import (
	"fmt"
	"log"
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

	count, err := pdfium.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pages:", count.PageCount)

	for i := 0; i < count.PageCount; i++ {
		page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: i}}
		text, err := pdfium.GetPageText(&requests.GetPageText{Page: page})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("page %d text: %q\n", i+1, text.Text)
	}

	page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: 0}}
	render, err := pdfium.RenderPageInDPI(&requests.RenderPageInDPI{Page: page, DPI: 100})
	if err != nil {
		log.Fatal(err)
	}
	defer render.Cleanup()

	img := render.Result.RenderedImage
	fmt.Printf("page 1 at 100 dpi: %d x %d pixels\n", render.Result.Width, render.Result.Height)
	fmt.Println("pixel in the margin:", img.At(20, 20))
	fmt.Println("pixel on the black rule:", img.At(400, 136))
}
