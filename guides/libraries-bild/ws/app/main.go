package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"github.com/anthonynsimon/bild/adjust"
	"github.com/anthonynsimon/bild/blur"
	"github.com/anthonynsimon/bild/effect"
	"github.com/anthonynsimon/bild/imgio"
	"github.com/anthonynsimon/bild/transform"
)

// photo makes a 400x300 picture so the program needs no input file.
func photo() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 255 / 400), uint8(y * 255 / 300), 128, 255})
		}
	}
	return img
}

func main() {
	dir, _ := os.MkdirTemp("", "bild")
	defer os.RemoveAll(dir)

	img := photo()
	thumb := transform.Resize(img, 200, 150, transform.Lanczos)
	soft := blur.Gaussian(thumb, 2)
	gray := effect.Grayscale(soft)
	fmt.Println("photo:", img.Bounds().Dx(), "x", img.Bounds().Dy(), " thumbnail:", gray.Bounds().Dx(), "x", gray.Bounds().Dy())

	outputs := []struct {
		name string
		enc  imgio.Encoder
	}{
		{"thumb.png", imgio.PNGEncoder()},
		{"thumb.jpg", imgio.JPEGEncoder(80)},
		{"thumb.bmp", imgio.BMPEncoder()},
		{"thumb.webp", imgio.WEBPEncoder(nil)},
	}
	for _, o := range outputs {
		path := filepath.Join(dir, o.name)
		if err := imgio.Save(path, gray, o.enc); err != nil {
			fmt.Println(o.name, "save failed:", err)
			continue
		}
		info, _ := os.Stat(path)
		back, err := imgio.Open(path)
		if err != nil {
			fmt.Println(o.name, "open failed:", err)
			continue
		}
		fmt.Printf("%-10s %6d bytes, opens as %d x %d\n", o.name, info.Size(), back.Bounds().Dx(), back.Bounds().Dy())
	}

	// Brightness multiplies each channel, so a channel at 0 has nothing to multiply.
	px := color.RGBA{0, 0, 128, 255}
	one := image.NewRGBA(image.Rect(0, 0, 1, 1))
	one.SetRGBA(0, 0, px)
	fmt.Println("brightness +0.5 on", px, "gives", adjust.Brightness(one, 0.5).RGBAAt(0, 0))
}
