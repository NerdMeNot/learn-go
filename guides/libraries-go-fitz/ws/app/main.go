package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gen2brain/go-fitz"
)

func main() {
	doc, err := fitz.New("sample.pdf")
	if err != nil {
		log.Fatal(err)
	}
	defer doc.Close()

	fmt.Println("pages:", doc.NumPage())

	for n := 0; n < doc.NumPage(); n++ {
		text, err := doc.Text(n)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("--- page %d ---\n%s", n+1, text)
	}

	big, err := doc.Image(0)
	if err != nil {
		log.Fatal(err)
	}
	b := big.Bounds()
	fmt.Printf("Image(0):        %d x %d pixels, %d MB\n", b.Dx(), b.Dy(), len(big.Pix)>>20)

	small, err := doc.ImageDPI(0, 72)
	if err != nil {
		log.Fatal(err)
	}
	b = small.Bounds()
	fmt.Printf("ImageDPI(0, 72): %d x %d pixels, %d MB\n", b.Dx(), b.Dy(), len(small.Pix)>>20)

	png, err := doc.ImagePNG(0, 72)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("page1.png", png, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("page1.png:", len(png), "bytes")
}
