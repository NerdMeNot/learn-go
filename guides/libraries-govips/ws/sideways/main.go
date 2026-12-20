package main

import (
	"fmt"
	"log"

	"github.com/davidbyttow/govips/v2/vips"

	"example.com/govipsdemo/internal/testimg"
)

// A phone held upright stores 1600x1200 pixels and an EXIF tag that says "turn this 90 degrees".
func phonePhoto() []byte {
	return testimg.WithOrientation(testimg.JPEG(testimg.Photo(1600, 1200)), 6)
}

func report(label string, buf []byte) {
	img, err := vips.NewImageFromBuffer(buf)
	if err != nil {
		log.Fatal(err)
	}
	defer img.Close()
	fmt.Printf("%-34s %4dx%-4d orientation tag: %d\n", label, img.Width(), img.Height(), img.Orientation())
}

func main() {
	vips.LoggingSettings(nil, vips.LogLevelWarning)
	vips.Startup(nil)
	defer vips.Shutdown()

	report("what the phone wrote", phonePhoto())

	// Shrink it, and strip the metadata for privacy, like the README's example 13.
	img, err := vips.NewImageFromBuffer(phonePhoto())
	if err != nil {
		log.Fatal(err)
	}
	if err := img.Resize(0.25, vips.KernelLanczos3); err != nil {
		log.Fatal(err)
	}
	stripped, _, err := img.ExportJpeg(&vips.JpegExportParams{Quality: 80, StripMetadata: true})
	if err != nil {
		log.Fatal(err)
	}
	report("Resize, then strip", stripped)
	img.Close()

	// The same, with AutoRotate first.
	img, err = vips.NewImageFromBuffer(phonePhoto())
	if err != nil {
		log.Fatal(err)
	}
	if err := img.AutoRotate(); err != nil {
		log.Fatal(err)
	}
	if err := img.Resize(0.25, vips.KernelLanczos3); err != nil {
		log.Fatal(err)
	}
	fixed, _, err := img.ExportJpeg(&vips.JpegExportParams{Quality: 80, StripMetadata: true})
	if err != nil {
		log.Fatal(err)
	}
	report("AutoRotate, Resize, then strip", fixed)
	img.Close()

	// And a thumbnail, which turns it upright on its own.
	thumb, err := vips.NewThumbnailFromBuffer(phonePhoto(), 400, 400, vips.InterestingNone)
	if err != nil {
		log.Fatal(err)
	}
	out, _, err := thumb.ExportJpeg(&vips.JpegExportParams{Quality: 80, StripMetadata: true})
	if err != nil {
		log.Fatal(err)
	}
	thumb.Close()
	report("NewThumbnailFromBuffer, then strip", out)
}
