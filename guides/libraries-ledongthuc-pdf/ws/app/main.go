package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/ledongthuc/pdf"

	"example.com/pdfs/sample"
)

func main() {
	path := filepath.Join(os.TempDir(), "invoice.pdf")
	if err := os.WriteFile(path, sample.Invoice(), 0o644); err != nil {
		log.Fatal(err)
	}

	f, r, err := pdf.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	fmt.Println("pages:", r.NumPage())

	text, err := r.GetPlainText()
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", b)
}
