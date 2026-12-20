package main

import (
	"errors"
	"fmt"

	"github.com/gen2brain/go-fitz"
)

func main() {
	doc, err := fitz.New("locked.pdf")
	fmt.Println("error:", err)
	fmt.Println("is ErrNeedsPassword:", errors.Is(err, fitz.ErrNeedsPassword))
	fmt.Println("doc is nil:", doc == nil)

	text, err := doc.Text(0)
	fmt.Printf("Text(0): %q, %v\n", text, err)
}
