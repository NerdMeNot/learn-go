package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/kovidgoyal/imaging"
)

func main() {
	// A 100x100 logo: a red disc on a fully transparent background.
	logo := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			if (x-50)*(x-50)+(y-50)*(y-50) < 40*40 {
				logo.SetNRGBA(x, y, color.NRGBA{R: 220, G: 30, B: 30, A: 255})
			}
		}
	}
	f, err := os.Create("logo.png")
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, logo); err != nil {
		log.Fatal(err)
	}
	f.Close()

	img, err := imaging.Open("logo.png")
	if err != nil {
		log.Fatal(err)
	}
	if err := imaging.Save(img, "logo.jpg"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("corner of logo.jpg:      ", corner("logo.jpg"))

	white, err := imaging.Open("logo.png", imaging.Background(color.White))
	if err != nil {
		log.Fatal(err)
	}
	if err := imaging.Save(white, "logo-white.jpg"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("corner of logo-white.jpg:", corner("logo-white.jpg"))
}

func corner(name string) color.NRGBA {
	img, err := imaging.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	return color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
}
