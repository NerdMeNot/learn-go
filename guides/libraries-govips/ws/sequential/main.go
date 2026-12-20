package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/davidbyttow/govips/v2/vips"

	"example.com/govipsdemo/internal/testimg"
)

// firstLine is the message of a govips error without the Go stack trace it carries.
func firstLine(err error) string {
	msg, _, _ := strings.Cut(err.Error(), "\nStack:")
	return strings.TrimSpace(msg)
}

func main() {
	warnings := 0
	vips.LoggingSettings(func(domain string, level vips.LogLevel, msg string) { warnings++ }, vips.LogLevelWarning)
	vips.Startup(nil)
	defer vips.Shutdown()

	os.WriteFile("photo.jpg", testimg.JPEG(testimg.Photo(2000, 1500)), 0o644)

	// The fastest way to a thumbnail, as the README puts it. Save it twice.
	thumb, err := vips.NewThumbnailFromFile("photo.jpg", 400, 400, vips.InterestingNone)
	if err != nil {
		log.Fatal(err)
	}
	defer thumb.Close()

	first, _, err := thumb.ExportJpeg(vips.NewJpegExportParams())
	fmt.Printf("first save:  %d bytes, error: %v\n", len(first), err)

	second, _, err := thumb.ExportJpeg(vips.NewJpegExportParams())
	fmt.Printf("second save: %d bytes\n", len(second))
	fmt.Printf("  error: %s\n", firstLine(err))
	fmt.Printf("  and %d more lines of Go stack trace inside the same error\n", strings.Count(err.Error(), "\n"))
	fmt.Printf("  libvips also logged %d warnings\n", warnings)

	// Load first, thumbnail second, and you can save as often as you like.
	img, err := vips.NewImageFromFile("photo.jpg")
	if err != nil {
		log.Fatal(err)
	}
	defer img.Close()
	if err := img.Thumbnail(400, 400, vips.InterestingNone); err != nil {
		log.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		buf, _, err := img.ExportJpeg(vips.NewJpegExportParams())
		fmt.Printf("load then Thumbnail, save %d: %d bytes, error: %v\n", i, len(buf), err)
	}
}
