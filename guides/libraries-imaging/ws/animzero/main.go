package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"log"

	"github.com/kovidgoyal/imaging"
)

func main() {
	// A 120x80 red GIF whose second frame is a blue patch,
	// 40x30 pixels, with its top-left corner at (20, 20).
	pal := color.Palette{color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}}
	background := image.NewPaletted(image.Rect(0, 0, 120, 80), pal)
	patch := image.NewPaletted(image.Rect(20, 20, 60, 50), pal)
	for i := range patch.Pix {
		patch.Pix[i] = 1
	}
	var buf bytes.Buffer
	err := gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{background, patch}, Delay: []int{20, 20}})
	if err != nil {
		log.Fatal(err)
	}

	// Half size, twice. The package-level Resize treats a 0 as "keep the
	// proportions". Does (*Image).Resize?
	for _, size := range [][2]int{{60, 40}, {60, 0}} {
		anim, _, err := imaging.DecodeAll(bytes.NewReader(buf.Bytes()))
		if err != nil {
			log.Fatal(err)
		}
		anim.Resize(size[0], size[1], imaging.Lanczos)

		var out bytes.Buffer
		if err := anim.EncodeAsPNG(&out); err != nil {
			log.Fatal(err)
		}
		again, _, err := imaging.DecodeAll(&out)
		if err != nil {
			log.Fatal(err)
		}
		second := again.Frames[1].Image
		fmt.Printf("Resize(%d, %d): metadata says %dx%d, patch at %v, pixel (15,5) is %v, pixel (15,20) is %v\n",
			size[0], size[1], anim.Metadata.PixelWidth, anim.Metadata.PixelHeight,
			anim.Frames[1].TopLeft, name(second.At(15, 5)), name(second.At(15, 20)))
	}
}

func name(c color.Color) string {
	r, _, b, _ := c.RGBA()
	switch {
	case r > b:
		return "red"
	case b > r:
		return "blue"
	}
	return "something else"
}
