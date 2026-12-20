package main

import (
	"fmt"
	"image"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func main() {
	face := basicfont.Face7x13
	text := "Gopher"

	// The dot is the left end of the baseline, in 26.6 fixed point.
	// fixed.P(x, y) takes whole pixels.
	dst := image.NewGray(image.Rect(0, 0, 44, 15))
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.White,
		Face: face,
		Dot:  fixed.P(1, 1+face.Ascent),
	}
	width := d.MeasureString(text)
	d.DrawString(text)

	fmt.Printf("%q is %d pixels wide; ascent %d, descent %d\n\n", text, width.Round(), face.Ascent, face.Descent)
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			if dst.GrayAt(x, y).Y > 127 {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}
