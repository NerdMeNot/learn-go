package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/ean"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

// blankBeforeFirstBar counts the light pixels at the left edge, along the middle row.
func blankBeforeFirstBar(img image.Image) int {
	b := img.Bounds()
	y := b.Min.Y + b.Dy()/2
	for x := b.Min.X; x < b.Max.X; x++ {
		if r, _, _, _ := img.At(x, y).RGBA(); r == 0 {
			return x - b.Min.X
		}
	}
	return b.Dx()
}

// throughPNG saves the picture and reads the file back, as a scanner would get it.
func throughPNG(img image.Image) image.Image {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		log.Fatal(err)
	}
	back, err := png.Decode(&buf)
	if err != nil {
		log.Fatal(err)
	}
	return back
}

func scan(img image.Image) string {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		log.Fatal(err)
	}
	res, err := oned.NewEAN13Reader().Decode(bmp, nil)
	if err != nil {
		return "error: " + err.Error()
	}
	return "read " + res.GetText()
}

// withMargin pastes the picture onto a white canvas, px pixels bigger on every side.
func withMargin(img image.Image, px int) image.Image {
	b := img.Bounds()
	canvas := image.NewGray(image.Rect(0, 0, b.Dx()+2*px, b.Dy()+2*px))
	draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(canvas, b.Add(image.Pt(px-b.Min.X, px-b.Min.Y)), img, b.Min, draw.Src)
	return canvas
}

func main() {
	product, err := ean.Encode("5901234123457")
	if err != nil {
		log.Fatal(err)
	}
	for _, width := range []int{190, 300, 330, 400} {
		scaled, err := barcode.Scale(product, width, 100)
		if err != nil {
			log.Fatal(err)
		}
		img := throughPNG(scaled)
		fmt.Printf("width %d: %d pixels per module, %2d blank pixels before the first bar, %s\n",
			width, width/95, blankBeforeFirstBar(img), scan(img))
	}

	// Scale to a whole number of pixels per module, then add the margin yourself.
	scaled, err := barcode.Scale(product, 95*3, 100)
	if err != nil {
		log.Fatal(err)
	}
	img := throughPNG(withMargin(scaled, 30))
	fmt.Printf("285 plus a 30 pixel margin: %d blank pixels before the first bar, %s\n", blankBeforeFirstBar(img), scan(img))
}
