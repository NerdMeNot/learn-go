package main

import (
	"fmt"
	"log"

	"github.com/disintegration/imaging"
)

func main() {
	img, err := imaging.Open("sideways.jpg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("disintegration/imaging Open:  %dx%d\n", img.Bounds().Dx(), img.Bounds().Dy())
}
