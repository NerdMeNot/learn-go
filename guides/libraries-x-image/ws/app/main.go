package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"log"

	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	"golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

//go:embed photo.b64
var photoB64 string

type encoder struct {
	name string
	fn   func(io.Writer, image.Image) error
}

var encoders = []encoder{
	{"PNG", png.Encode},
	{"JPEG", func(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, &jpeg.Options{Quality: 85}) }},
	{"BMP", bmp.Encode},
	{"TIFF", func(w io.Writer, m image.Image) error { return tiff.Encode(w, m, nil) }},
	{"TIFF+deflate", func(w io.Writer, m image.Image) error {
		return tiff.Encode(w, m, &tiff.Options{Compression: tiff.Deflate})
	}},
}

func main() {
	photo, err := base64.StdEncoding.DecodeString(photoB64)
	if err != nil {
		log.Fatal(err)
	}
	img, format, err := image.Decode(bytes.NewReader(photo))
	if err != nil {
		log.Fatal(err)
	}
	b := img.Bounds()
	fmt.Printf("decoded a %s file: %d x %d, held as %T\n", format, b.Dx(), b.Dy(), img)

	// Half the size. Scale takes the destination rectangle, the source and
	// the source rectangle: it never works out an aspect ratio for you.
	small := image.NewRGBA(image.Rect(0, 0, b.Dx()/2, b.Dy()/2))
	draw.CatmullRom.Scale(small, small.Bounds(), img, b, draw.Src, nil)
	fmt.Printf("scaled to %d x %d\n\n", small.Bounds().Dx(), small.Bounds().Dy())

	fmt.Printf("%-13s %10s %10s\n", "written as", "full", "half")
	for _, e := range encoders {
		var full, half bytes.Buffer
		if err := e.fn(&full, img); err != nil {
			log.Fatal(err)
		}
		if err := e.fn(&half, small); err != nil {
			log.Fatal(err)
		}
		// Read the header back: the format name comes from the registered decoders.
		cfg, name, err := image.DecodeConfig(bytes.NewReader(full.Bytes()))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-13s %10d %10d   reads back as %s %dx%d\n", e.name, full.Len(), half.Len(), name, cfg.Width, cfg.Height)
	}
}
