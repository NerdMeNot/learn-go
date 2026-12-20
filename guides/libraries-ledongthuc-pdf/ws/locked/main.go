package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"

	"example.com/pdfs/sample"
)

func main() {
	data := sample.Locked()
	file := bytes.NewReader(data)
	size := int64(len(data))

	_, err := pdf.NewReader(file, size)
	fmt.Println("NewReader:", err)

	try := func(guesses ...string) {
		next := 0
		r, err := pdf.NewReaderEncrypted(file, size, func() string {
			if next == len(guesses) {
				fmt.Println("  out of guesses, returning \"\"")
				return ""
			}
			next++
			fmt.Printf("  asked for a password, trying %q\n", guesses[next-1])
			return guesses[next-1]
		})
		if err != nil {
			fmt.Println("NewReaderEncrypted:", err)
			return
		}
		text, err := r.GetPlainText()
		if err != nil {
			fmt.Println("GetPlainText:", err)
			return
		}
		b, _ := io.ReadAll(text)
		fmt.Printf("opened, text %q\n", b)
	}

	try("123456", "letmein")
	try("123456", "secret")
}
