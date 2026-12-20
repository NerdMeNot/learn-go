package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"os"

	"github.com/kovidgoyal/imaging"
)

func main() {
	// A 300x200 picture, stored the way a phone held on its side stores it:
	// the pixels are landscape and an EXIF tag says "turn this 90 degrees".
	src := image.NewRGBA(image.Rect(0, 0, 300, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, nil); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("sideways.jpg", withOrientation(buf.Bytes(), 6), 0o644); err != nil {
		log.Fatal(err)
	}

	cfg, _, err := imaging.OpenConfig("sideways.jpg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("OpenConfig:                   %dx%d\n", cfg.Width, cfg.Height)

	img, err := imaging.Open("sideways.jpg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open:                         %dx%d\n", img.Bounds().Dx(), img.Bounds().Dy())

	raw, err := imaging.Open("sideways.jpg", imaging.AutoOrientation(false))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open, AutoOrientation(false): %dx%d\n", raw.Bounds().Dx(), raw.Bounds().Dy())
}

// withOrientation puts an EXIF block with the Orientation tag right after
// the JPEG's start-of-image marker.
func withOrientation(jpegData []byte, orientation byte) []byte {
	exif := []byte("Exif\x00\x00")
	// A big-endian TIFF header, then a directory with one entry:
	// tag 0x0112 (Orientation), type short, count 1, and the value.
	exif = append(exif, "MM\x00\x2a\x00\x00\x00\x08\x00\x01"...)
	exif = append(exif, 0x01, 0x12, 0x00, 0x03, 0x00, 0x00, 0x00, 0x01)
	exif = append(exif, 0x00, orientation, 0x00, 0x00)
	// No second directory.
	exif = append(exif, 0x00, 0x00, 0x00, 0x00)

	n := len(exif) + 2
	out := append([]byte{}, jpegData[:2]...)
	out = append(out, 0xFF, 0xE1, byte(n>>8), byte(n))
	out = append(out, exif...)
	return append(out, jpegData[2:]...)
}
