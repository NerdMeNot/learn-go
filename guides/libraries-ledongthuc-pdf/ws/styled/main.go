package main

import (
	"bytes"
	"fmt"

	"github.com/ledongthuc/pdf"

	"example.com/pdfs/sample"
)

func show(name string, data []byte) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		panic(err)
	}
	sentences, err := r.GetStyledTexts()
	if err != nil {
		panic(err)
	}
	fmt.Println(name)
	page := r.Page(1)
	for _, font := range page.Fonts() {
		f := page.Font(font)
		fmt.Printf("  font %s: %s, %s, %s\n", font, f.BaseFont(), f.V.Key("Subtype"), f.V.Key("Encoding"))
	}
	for _, s := range sentences {
		fmt.Printf("  %-8s %2.0fpt  %q\n", s.Font, s.FontSize, s.S)
	}
}

func main() {
	show("written with gopdf and a TrueType font:", sample.Invoice())
	show("written with fpdf and built-in Helvetica:", sample.InvoiceCore())
}
