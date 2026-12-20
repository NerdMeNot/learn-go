package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"log"

	"github.com/davidbyttow/govips/v2/vips"
)

// threeFrames makes a 200x100 GIF whose three frames are red, green and blue.
func threeFrames() []byte {
	anim := &gif.GIF{}
	for _, c := range []color.Color{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 255, 255}} {
		frame := image.NewPaletted(image.Rect(0, 0, 200, 100), palette.Plan9)
		for i := range frame.Pix {
			frame.Pix[i] = uint8(frame.Palette.Index(c))
		}
		anim.Image = append(anim.Image, frame)
		anim.Delay = append(anim.Delay, 20)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, anim); err != nil {
		log.Fatal(err)
	}
	return buf.Bytes()
}

func main() {
	vips.LoggingSettings(nil, vips.LogLevelWarning)
	vips.Startup(nil)
	defer vips.Shutdown()

	data := threeFrames()
	std, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("the GIF has %d frames\n", len(std.Image))

	// shrink resizes an image to half size, saves it as a GIF and counts the frames that come out.
	shrink := func(img *vips.ImageRef) string {
		defer img.Close()
		if err := img.Resize(0.5, vips.KernelLanczos3); err != nil {
			log.Fatal(err)
		}
		out, _, err := img.ExportGIF(vips.NewGifExportParams())
		if err != nil {
			log.Fatal(err)
		}
		back, err := gif.DecodeAll(bytes.NewReader(out))
		if err != nil {
			log.Fatal(err)
		}
		b := back.Image[0].Bounds()
		return fmt.Sprintf("%d frame(s), %dx%d", len(back.Image), b.Dx(), b.Dy())
	}

	// Default load.
	img, err := vips.NewImageFromBuffer(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("NewImageFromBuffer: Pages() says %d, image is %dx%d\n", img.Pages(), img.Width(), img.Height())
	fmt.Printf("  resized and saved: %s\n", shrink(img))

	// Ask for every frame.
	params := vips.NewImportParams()
	params.NumPages.Set(-1)
	img, err = vips.LoadImageFromBuffer(data, params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("with NumPages -1:   Pages() says %d, image is %dx%d (each page %d high)\n", img.Pages(), img.Width(), img.Height(), img.PageHeight())
	fmt.Printf("  resized and saved: %s\n", shrink(img))
}
