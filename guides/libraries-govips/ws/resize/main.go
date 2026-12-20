package main

import (
	"fmt"
	"log"

	"github.com/davidbyttow/govips/v2/vips"

	"example.com/govipsdemo/internal/testimg"
)

func main() {
	vips.LoggingSettings(nil, vips.LogLevelWarning)
	vips.Startup(nil)
	defer vips.Shutdown()

	photo := testimg.JPEG(testimg.Photo(1600, 1200))

	// You want a half-size picture and a quarter-size picture of the same photo.
	img, err := vips.NewImageFromBuffer(photo)
	if err != nil {
		log.Fatal(err)
	}
	defer img.Close()
	fmt.Printf("loaded          %dx%d\n", img.Width(), img.Height())

	if err := img.Resize(0.5, vips.KernelLanczos3); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Resize(0.5)     %dx%d\n", img.Width(), img.Height())

	if err := img.Resize(0.25, vips.KernelLanczos3); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Resize(0.25)    %dx%d\n", img.Width(), img.Height())

	// The same two sizes, each from a fresh copy of the original.
	for _, scale := range []float64{0.5, 0.25} {
		fresh, err := vips.NewImageFromBuffer(photo)
		if err != nil {
			log.Fatal(err)
		}
		if err := fresh.Resize(scale, vips.KernelLanczos3); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("fresh, %-8v %dx%d\n", scale, fresh.Width(), fresh.Height())
		fresh.Close()
	}
}
