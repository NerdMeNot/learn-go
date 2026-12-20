package main

import (
	"fmt"
	"image"

	"github.com/fogleman/gg"
)

func main() {
	fmt.Println("Fill, then Stroke:")
	badge(func(dc *gg.Context) {
		dc.SetRGB(1, 0, 0)
		dc.Fill()
		dc.SetRGB(0, 0, 0)
		dc.Stroke()
	})

	fmt.Println()
	fmt.Println("FillPreserve, then Stroke:")
	badge(func(dc *gg.Context) {
		dc.SetRGB(1, 0, 0)
		dc.FillPreserve()
		dc.SetRGB(0, 0, 0)
		dc.Stroke()
	})
}

// badge draws a circle path onto a white canvas, calls paint to fill and
// stroke it, and prints the result: o is red, # is black,
// a space is white and . is a blend of two.
func badge(paint func(dc *gg.Context)) {
	dc := gg.NewContext(26, 13)
	dc.SetRGB(1, 1, 1)
	dc.Clear()
	dc.SetLineWidth(2)
	dc.DrawCircle(13, 6.5, 5.5)
	paint(dc)

	img := dc.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		line := ""
		for x := b.Min.X; x < b.Max.X; x++ {
			line += glyph(img, x, y)
		}
		fmt.Println(line)
	}
}

func glyph(img image.Image, x, y int) string {
	r, g, _, _ := img.At(x, y).RGBA()
	r, g = r>>8, g>>8
	switch {
	case g > 240:
		return " "
	case r > 240 && g < 20:
		return "o"
	case r < 20 && g < 20:
		return "#"
	default:
		return "."
	}
}
