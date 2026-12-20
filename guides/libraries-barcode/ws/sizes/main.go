package main

import (
	"bytes"
	"fmt"
	"image/png"
	"log"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

func main() {
	schemes := []struct {
		name   string
		scheme barcode.ColorScheme
	}{
		{"default (ColorScheme16)", barcode.ColorScheme16},
		{"ColorScheme8", barcode.ColorScheme8},
		{"ColorScheme24", barcode.ColorScheme24},
		{"ColorScheme1", barcode.ColorScheme1},
	}
	for _, s := range schemes {
		code, err := qr.EncodeWithColor("https://example.com/tickets/12345", qr.M, qr.Auto, s.scheme)
		if err != nil {
			log.Fatal(err)
		}
		scaled, err := barcode.Scale(code, 200, 200)
		if err != nil {
			log.Fatal(err)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, scaled); err != nil {
			log.Fatal(err)
		}
		size := buf.Len()
		back, err := png.Decode(&buf)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-24s %5d bytes, decodes as %T\n", s.name, size, back)
	}
}
