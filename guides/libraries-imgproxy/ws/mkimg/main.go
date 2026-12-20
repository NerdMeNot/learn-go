// Command mkimg writes the two pictures the other programs ask imgproxy about:
// a small colourful one, and a very large, very plain one.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
)

func save(name string, img image.Image) {
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

func main() {
	if err := os.MkdirAll("images", 0o755); err != nil {
		log.Fatal(err)
	}

	// photo.png: 400 x 200, a gradient with a dark stripe every 40 pixels.
	photo := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			c := color.RGBA{R: uint8(x * 255 / 399), G: uint8(y * 255 / 199), B: 160, A: 255}
			if x%40 < 4 {
				c = color.RGBA{R: 20, G: 20, B: 40, A: 255}
			}
			photo.Set(x, y, c)
		}
	}
	save("images/photo.png", photo)

	// bomb.png: 10,000 x 10,000 pixels of one grey. That is 100 megapixels,
	// and it squeezes down to a file that is small enough to email.
	save("images/bomb.png", image.NewGray(image.Rect(0, 0, 10000, 10000)))
}
