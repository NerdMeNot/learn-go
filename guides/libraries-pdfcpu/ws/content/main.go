package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"example.com/pdfdemo/testpdf"
)

func main() {
	dir, err := os.MkdirTemp("", "pdfs")
	check(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "hello.pdf")
	check(testpdf.Make(path, "Hello", 1))

	f, err := os.Open(path)
	check(err)
	defer f.Close()

	show := func(r io.Reader, page int) error {
		var b bytes.Buffer
		if _, err := b.ReadFrom(r); err != nil {
			return err
		}
		fmt.Printf("page %d: %q\n", page, b.String())
		return nil
	}
	check(api.ExtractContent(context.Background(), f, nil, show, model.NewStatelessConfiguration()))
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
