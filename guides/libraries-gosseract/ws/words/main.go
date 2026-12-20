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

	img := scan.Lines(1, "Total due            225.50", "Order O1l 5B")
	if err := client.SetImageFromBytes(scan.PNG(img)); err != nil {
		log.Fatal(err)
	}
	boxes, err := client.GetBoundingBoxes(gosseract.RIL_WORD)
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range boxes {
		fmt.Printf("%-8q %-18v confidence %.0f\n", b.Word, b.Box, b.Confidence)
	}
}
