package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/anthonynsimon/bild/imgio"
	"github.com/anthonynsimon/bild/transform"
)

func main() {
	dir, _ := os.MkdirTemp("", "bild")
	defer os.RemoveAll(dir)

	photo := image.NewRGBA(image.Rect(0, 0, 400, 300))

	// 300 wide, and "whatever height keeps the proportions" (0).
	thumb := transform.Resize(photo, 300, 0, transform.Linear)
	fmt.Println("size:", thumb.Bounds().Dx(), "x", thumb.Bounds().Dy())

	for _, name := range []string{"thumb.png", "thumb.jpg"} {
		path := filepath.Join(dir, name)
		enc := imgio.PNGEncoder()
		if name == "thumb.jpg" {
			enc = imgio.JPEGEncoder(80)
		}
		err := imgio.Save(path, thumb, enc)
		info, _ := os.Stat(path)
		back, openErr := imgio.Open(path)
		fmt.Printf("%s: Save returned %v\n  file is %d bytes, ", name, err, info.Size())
		if openErr != nil {
			fmt.Println("Open says:", openErr)
		} else {
			fmt.Println("Open gives an image of", back.Bounds().Dx(), "x", back.Bounds().Dy())
		}
	}

	// Working the height out yourself.
	height := photo.Bounds().Dy() * 300 / photo.Bounds().Dx()
	fixed := transform.Resize(photo, 300, height, transform.Linear)
	fmt.Println("with the height worked out:", fixed.Bounds().Dx(), "x", fixed.Bounds().Dy())
}
