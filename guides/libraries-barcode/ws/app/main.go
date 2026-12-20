package main

import (
	"fmt"
	"image/png"
	"log"
	"os"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/qr"
)

func save(name string, bc barcode.Barcode, w, h int) {
	scaled, err := barcode.Scale(bc, w, h)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, scaled); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-8s %-24q made %v, scaled to %v, saved as %s\n",
		bc.Metadata().CodeKind, bc.Content(), bc.Bounds().Size(), scaled.Bounds().Size(), name)
}

func main() {
	ticket, err := qr.Encode("https://example.com/tickets/12345", qr.M, qr.Auto)
	if err != nil {
		log.Fatal(err)
	}
	save("ticket.png", ticket, 200, 200)

	label, err := code128.Encode("ORDER-10432")
	if err != nil {
		log.Fatal(err)
	}
	save("label.png", label, 400, 100)
}
