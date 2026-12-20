package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/anthonynsimon/bild/transform"
)

func main() {
	red := color.RGBA{255, 0, 0, 255}
	blue := color.RGBA{0, 0, 255, 255}

	for _, angle := range []float64{90, 360} {
		original := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for i := 0; i < len(original.Pix); i += 4 {
			copy(original.Pix[i:], []uint8{255, 0, 0, 255})
		}

		rotated := transform.Rotate(original, angle, nil)
		// Paint every pixel of the rotated copy blue, say for a watermark.
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				rotated.SetRGBA(x, y, blue)
			}
		}
		fmt.Printf("rotate %3.0f: original pixel is now %v (it was %v)\n", angle, original.RGBAAt(0, 0), red)
	}
}
