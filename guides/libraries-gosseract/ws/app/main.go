package main

import (
	"fmt"
	"log"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	img := scan.Lines(1,
		"INVOICE 2026-0417",
		"Plumbing repair      180.00",
		"Call-out fee          45.50",
		"Total due            225.50",
	)

	client := gosseract.NewClient()
	defer client.Close()

	fmt.Println("tesseract", client.Version())

	if err := client.SetImageFromBytes(scan.PNG(img)); err != nil {
		log.Fatal(err)
	}
	text, err := client.Text()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)
}
