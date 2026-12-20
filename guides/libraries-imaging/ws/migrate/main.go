package main

import (
	"fmt"
	"image"
	"log"

	"github.com/kovidgoyal/imaging"
)

func main() {
	img, err := imaging.Open("small.jpg")
	if err != nil {
		log.Fatal(err)
	}
	var small *image.NRGBA = imaging.Resize(img, 100, 0, imaging.Lanczos)
	fmt.Println(small.Bounds())
}
