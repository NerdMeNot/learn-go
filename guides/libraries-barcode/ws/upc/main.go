package main

import (
	"fmt"
	"log"

	"github.com/boombuler/barcode/ean"
)

func main() {
	// A US product code (UPC-A): twelve digits, and the last one is already the check digit.
	upc := "036000291452"

	wrong, err := ean.Encode(upc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Encode(upc):       ", wrong.Content())

	// EAN-13 is a UPC-A with a 0 in front.
	right, err := ean.Encode("0" + upc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(`Encode("0" + upc): `, right.Content())
}
