package main

import (
	"fmt"
	"image"
	"log"
	"strings"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/qr"
)

func dark(img image.Image, x, y int) bool {
	b := img.Bounds()
	if x >= b.Max.X || y >= b.Max.Y {
		return false
	}
	r, _, _, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
	return r == 0
}

// draw prints two rows of pixels per line of text.
func draw(img image.Image) {
	b := img.Bounds()
	for y := 0; y < b.Dy(); y += 2 {
		var line strings.Builder
		for x := 0; x < b.Dx(); x++ {
			top, bottom := dark(img, x, y), dark(img, x, y+1)
			switch {
			case top && bottom:
				line.WriteString("█")
			case top:
				line.WriteString("▀")
			case bottom:
				line.WriteString("▄")
			default:
				line.WriteString(" ")
			}
		}
		fmt.Println(line.String())
	}
}

func main() {
	hello, err := qr.Encode("HELLO", qr.L, qr.Auto)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%T, bounds %v\n", hello, hello.Bounds())
	draw(hello)

	g, err := code128.Encode("GO")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\n%T, bounds %v\n", g, g.Bounds())
	draw(g)

	tall, err := barcode.Scale(g, 57, 4)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nscaled to 57x4: bounds %v\n", tall.Bounds())
	draw(tall)

	_, err = barcode.Scale(g, 40, 40)
	fmt.Println("\nscaled to 40x40:", err)
}
