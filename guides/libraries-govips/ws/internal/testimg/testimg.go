// Package testimg makes the pictures the demos work on, so every program here is
// self-contained: a made-up "photo" (a sky, a ground, some discs and a little noise),
// and a JPEG that carries an EXIF orientation tag the way a phone's camera writes one.
package testimg

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand"
)

// Photo returns a w by h picture. A red square marks the top-left corner of the
// stored pixels, so you can tell when an image has been turned.
func Photo(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewSource(1))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b := 70+90*y/h, 120+80*y/h, 230-150*y/h // sky to ground
			if (x/(w/8)+y/(h/6))%2 == 0 {
				r, g, b = r-25, g-25, b-25 // a faint chequerboard of light and shade
			}
			n := rng.Intn(31) - 15 // noise, so it isn't too easy to compress
			img.SetRGBA(x, y, color.RGBA{clamp(r + n), clamp(g + n), clamp(b + n), 255})
		}
	}
	for y := 0; y < h/10; y++ {
		for x := 0; x < w/10; x++ {
			img.SetRGBA(x, y, color.RGBA{220, 30, 30, 255})
		}
	}
	return img
}

func clamp(v int) uint8 {
	return uint8(max(0, min(255, v)))
}

// JPEG encodes the picture as a JPEG at quality 90.
func JPEG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// WithOrientation returns the JPEG with an EXIF APP1 segment, right after the start-of-image
// marker, that holds a single tag: Orientation (0x0112) set to the given value.
func WithOrientation(jpg []byte, orientation byte) []byte {
	exif := []byte{
		'E', 'x', 'i', 'f', 0, 0, // identifier
		'M', 'M', 0, 42, 0, 0, 0, 8, // big-endian TIFF header, first directory at offset 8
		0, 1, // one entry
		0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, orientation, 0, 0, // Orientation, type SHORT, count 1
		0, 0, 0, 0, // no next directory
	}
	n := len(exif) + 2
	seg := append([]byte{0xFF, 0xE1, byte(n >> 8), byte(n)}, exif...)
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	return append(out, jpg[2:]...)
}
