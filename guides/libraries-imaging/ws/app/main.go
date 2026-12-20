package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"os"

	"github.com/kovidgoyal/imaging"
)

func main() {
	// A 600x400 test picture: a gradient with a white square in the middle.
	src := image.NewRGBA(image.Rect(0, 0, 600, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 600; x++ {
			c := color.RGBA{R: uint8(x * 255 / 600), G: uint8(y * 255 / 400), B: 160, A: 255}
			if x >= 250 && x < 350 && y >= 150 && y < 250 {
				c = color.RGBA{R: 255, G: 255, B: 255, A: 255}
			}
			src.Set(x, y, c)
		}
	}
	f, err := os.Create("photo.jpg")
	if err != nil {
		log.Fatal(err)
	}
	if err := jpeg.Encode(f, src, nil); err != nil {
		log.Fatal(err)
	}
	f.Close()

	img, err := imaging.Open("photo.jpg")
	if err != nil {
		log.Fatal(err)
	}
	show("opened", img)
	show("Resize(img, 300, 0)", imaging.Resize(img, 300, 0, imaging.Lanczos))
	show("Fit(img, 200, 200)", imaging.Fit(img, 200, 200, imaging.Lanczos))
	show("Fit(img, 1000, 1000)", imaging.Fit(img, 1000, 1000, imaging.Lanczos))
	show("Fill(img, 200, 200)", imaging.Fill(img, 200, 200, imaging.Center, imaging.Lanczos))
	show("Rotate90(img)", imaging.Rotate90(img))

	thumb := imaging.Fill(img, 200, 200, imaging.Center, imaging.Lanczos)
	for _, name := range []string{"thumb.png", "thumb.jpg"} {
		if err := imaging.Save(thumb, name); err != nil {
			log.Fatal(err)
		}
	}
	if err := imaging.Save(thumb, "thumb60.jpg", imaging.JPEGQuality(60)); err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"photo.jpg", "thumb.png", "thumb.jpg", "thumb60.jpg"} {
		st, err := os.Stat(name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-12s %6d bytes\n", name, st.Size())
	}
}

func show(what string, img image.Image) {
	b := img.Bounds()
	fmt.Printf("%-22s %dx%d\n", what, b.Dx(), b.Dy())
}
