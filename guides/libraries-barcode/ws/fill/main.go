package main

import (
	"bytes"
	"fmt"
	"image/color"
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
		{"default", barcode.ColorScheme16},
		{"ColorScheme32", barcode.ColorScheme32},
		{"ColorScheme1", barcode.ColorScheme1},
		{"own palette", barcode.NewPalettedColorScheme(color.Black, color.White, color.Transparent)},
	}
	for _, s := range schemes {
		code, err := qr.EncodeWithColor("https://example.com/tickets/12345", qr.M, qr.Auto, s.scheme)
		if err != nil {
			log.Fatal(err)
		}
		// 29 modules in a 300 pixel square: ten pixels each, five pixels of padding all round.
		padded, err := barcode.ScaleWithFill(code, 300, 300, color.Transparent)
		if err != nil {
			log.Fatal(err)
		}
		// Save it and read it back, as whoever opens the file will.
		var buf bytes.Buffer
		if err := png.Encode(&buf, padded); err != nil {
			log.Fatal(err)
		}
		img, err := png.Decode(&buf)
		if err != nil {
			log.Fatal(err)
		}
		r, g, b, a := img.At(0, 0).RGBA()
		fmt.Printf("%-14s corner pixel: red %3d, green %3d, blue %3d, alpha %3d\n", s.name, r>>8, g>>8, b>>8, a>>8)
	}
}
