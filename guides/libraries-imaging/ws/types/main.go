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
	src := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 90, A: 255})
		}
	}
	f, err := os.Create("small.jpg")
	if err != nil {
		log.Fatal(err)
	}
	if err := jpeg.Encode(f, src, nil); err != nil {
		log.Fatal(err)
	}
	f.Close()

	img, err := imaging.Open("small.jpg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Open                    %T\n", img)
	fmt.Printf("Resize to 100x50        %T\n", imaging.Resize(img, 100, 50, imaging.Lanczos))
	fmt.Printf("Resize to 200x100       %T\n", imaging.Resize(img, 200, 100, imaging.Lanczos))
	fmt.Printf("Fit into 400x400        %T\n", imaging.Fit(img, 400, 400, imaging.Lanczos))
	fmt.Printf("Fit into 100x100        %T\n", imaging.Fit(img, 100, 100, imaging.Lanczos))
	fmt.Printf("Crop                    %T\n", imaging.Crop(img, image.Rect(0, 0, 50, 50)))
}
