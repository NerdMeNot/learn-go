package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/gen2brain/go-fitz"
)

func main() {
	doc, err := fitz.New("sample.pdf")
	if err != nil {
		log.Fatal(err)
	}
	defer doc.Close()

	title := doc.Metadata()["title"]
	fmt.Println("length:", len(title))
	fmt.Println("== \"Invoice 2027-014\":", title == "Invoice 2027-014")
	fmt.Printf("first 20 bytes: %q\n", title[:20])
	fmt.Printf("trimmed: %q\n", strings.TrimRight(title, "\x00"))
}
