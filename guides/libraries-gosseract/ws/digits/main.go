package main

import (
	"fmt"
	"log"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	client := gosseract.NewClient()
	defer client.Close()

	img := scan.Lines(1, "Total due            225.50")
	if err := client.SetImageFromBytes(scan.PNG(img)); err != nil {
		log.Fatal(err)
	}

	text, err := client.Text()
	fmt.Printf("as it comes: %q %v\n", text, err)

	client.SetWhitelist("0123456789.")
	text, err = client.Text()
	fmt.Printf("digits only: %q %v\n", text, err)
}
