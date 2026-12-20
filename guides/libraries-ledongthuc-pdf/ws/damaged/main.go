package main

import (
	"bytes"
	"fmt"

	"github.com/ledongthuc/pdf"

	"example.com/pdfs/sample"
)

func main() {
	data := sample.Damaged()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	fmt.Println("NewReader:", err)
	page := r.Page(1)

	_, err = r.GetPlainText()
	fmt.Println("GetPlainText:", err)
	_, err = r.GetStyledTexts()
	fmt.Println("GetStyledTexts:", err)
	_, err = page.GetTextByRow()
	fmt.Println("GetTextByRow:", err)

	defer func() {
		fmt.Println("Content panicked:", recover())
	}()
	page.Content()
	fmt.Println("Content: no problem")
}
