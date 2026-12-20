package main

import (
	"fmt"
	"image"
	"log"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font/gofont/goregular"
)

func main() {
	font, err := truetype.Parse(goregular.TTF)
	if err != nil {
		log.Fatal(err)
	}

	dc := gg.NewContext(72, 28)
	dc.SetRGB(1, 1, 1)
	dc.Clear()

	dc.SetRGB(0.1, 0.1, 0.1)
	dc.DrawRoundedRectangle(1, 1, 70, 26, 9)
	dc.Fill()

	dc.SetFontFace(truetype.NewFace(font, &truetype.Options{Size: 18}))
	dc.SetRGB(1, 1, 1)
	dc.DrawStringAnchored("gg", 36, 14, 0.5, 0.35)

	if err := dc.SavePNG("badge.png"); err != nil {
		log.Fatal(err)
	}

	// Read it back, to show that the file is an ordinary PNG.
	img, err := gg.LoadPNG("badge.png")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("saved badge.png:", img.Bounds().Size())
	fmt.Println()
	draw(img)
}

// draw prints one character per pixel: a space for light, # for dark.
func draw(img image.Image) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		line := make([]byte, 0, b.Dx())
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			lum := (r + g + bl) / 3 >> 8
			switch {
			case lum > 170:
				line = append(line, ' ')
			case lum > 60:
				line = append(line, '+')
			default:
				line = append(line, '#')
			}
		}
		fmt.Println(string(line))
	}
}
