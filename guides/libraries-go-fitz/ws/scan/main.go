package main

import (
	"fmt"
	"log"

	"github.com/gen2brain/go-fitz"
)

func main() {
	doc, err := fitz.New("scan.pdf")
	if err != nil {
		log.Fatal(err)
	}
	defer doc.Close()

	text, err := doc.Text(0)
	fmt.Printf("Text(0): %q, error: %v\n", text, err)

	img, err := doc.ImageDPI(0, 72)
	if err != nil {
		log.Fatal(err)
	}
	dark := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] < 128 {
			dark++
		}
	}
	fmt.Println("dark pixels on the page:", dark)
}
