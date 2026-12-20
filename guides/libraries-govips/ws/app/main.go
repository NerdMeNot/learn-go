package main

import (
	"fmt"
	"log"
	"os"

	"github.com/davidbyttow/govips/v2/vips"

	"example.com/govipsdemo/internal/testimg"
)

func main() {
	vips.LoggingSettings(nil, vips.LogLevelWarning)
	vips.Startup(nil)
	defer vips.Shutdown()

	// A 2000x1500 stand-in for a photo, saved the way any camera would.
	original := testimg.JPEG(testimg.Photo(2000, 1500))
	os.WriteFile("photo.jpg", original, 0o644)
	fmt.Printf("libvips %s\n", vips.Version)
	fmt.Printf("photo.jpg  2000x1500  %6d bytes\n", len(original))

	// Load it, and shrink it to fit inside 400x400, without cropping.
	img, err := vips.NewImageFromFile("photo.jpg")
	if err != nil {
		log.Fatal(err)
	}
	defer img.Close()
	if err := img.Thumbnail(400, 400, vips.InterestingNone); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("thumbnail  %dx%d\n", img.Width(), img.Height())

	jpg, _, err := img.ExportJpeg(vips.NewJpegExportParams())
	if err != nil {
		log.Fatal(err)
	}
	webp, _, err := img.ExportWebp(vips.NewWebpExportParams())
	if err != nil {
		log.Fatal(err)
	}
	png, _, err := img.ExportPng(vips.NewPngExportParams())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("as JPEG    %6d bytes\n", len(jpg))
	fmt.Printf("as WebP    %6d bytes\n", len(webp))
	fmt.Printf("as PNG     %6d bytes\n", len(png))
}
