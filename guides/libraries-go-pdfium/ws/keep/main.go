package main

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"time"

	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/responses"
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
	renderPage := func(index int) *responses.RenderPageInDPI {
		page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: index}}
		r, err := pdfium.RenderPageInDPI(&requests.RenderPageInDPI{Page: page, DPI: 100})
		if err != nil {
			log.Fatal(err)
		}
		return r
	}

	render := renderPage(0)
	img := render.Result.RenderedImage.(*image.RGBA)
	pristine := bytes.Clone(img.Pix) // our own copy, made while the render is alive
	fmt.Printf("%d bytes of pixels\n", len(img.Pix))
	fmt.Println("bytes that differ from the copy, right after the render:", differ(img.Pix, pristine))

	render.Cleanup()
	fmt.Println("after Cleanup:", differ(img.Pix, pristine))

	renderPage(1).Cleanup()
	fmt.Println("after rendering page 2:", differ(img.Pix, pristine))
}

func differ(a, b []byte) int {
	n := 0
	for i := range a {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}
