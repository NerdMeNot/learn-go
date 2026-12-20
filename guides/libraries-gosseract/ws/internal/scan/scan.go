// Package scan makes the pictures the demos read, so every program here is
// self-contained: lines of text drawn in black on white with the plain bitmap
// font from golang.org/x/image.
package scan

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Lines draws each line of text on its own row, black on white, with every pixel of
// the font's own 7x13 letters repeated scale times, and returns the picture.
func Lines(scale int, lines ...string) *image.Gray {
	face := basicfont.Face7x13
	small := image.NewGray(image.Rect(0, 0, 7*52, 20*len(lines)+12))
	draw.Draw(small, small.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	d := font.Drawer{Dst: small, Src: image.NewUniform(color.Black), Face: face}
	for i, line := range lines {
		d.Dot = fixed.P(8, 20*i+20)
		d.DrawString(line)
	}
	return enlarge(small, scale)
}

// enlarge repeats every pixel n times in both directions.
func enlarge(src *image.Gray, n int) *image.Gray {
	b := src.Bounds()
	dst := image.NewGray(image.Rect(0, 0, b.Dx()*n, b.Dy()*n))
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			dst.SetGray(x, y, src.GrayAt(x/n, y/n))
		}
	}
	return dst
}

// PNG returns the picture encoded as a PNG file.
func PNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
