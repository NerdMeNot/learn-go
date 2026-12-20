package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"

	"example.com/pdfs/sample"
)

func main() {
	data := sample.Scan()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		panic(err)
	}
	text, err := r.GetPlainText()
	b, _ := io.ReadAll(text)
	fmt.Printf("pages: %d, text: %q, error: %v\n", r.NumPage(), b, err)
}
