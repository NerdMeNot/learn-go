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
	// A three-frame GIF, 120x80: a red, a blue and a green screen.
	pal := color.Palette{color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}, color.RGBA{G: 255, A: 255}}
	g := &gif.GIF{}
	for i := range pal {
		frame := image.NewPaletted(image.Rect(0, 0, 120, 80), pal)
		for j := range frame.Pix {
			frame.Pix[j] = uint8(i)
		}
		g.Image = append(g.Image, frame)
		g.Delay = append(g.Delay, 20)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		log.Fatal(err)
	}

	anim, _, err := imaging.DecodeAll(&buf)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("decoded: ", len(anim.Frames), "frames,", anim.Bounds().Dx(), "x", anim.Bounds().Dy(), ", delay", anim.Frames[0].Delay)

	anim.Resize(60, 40, imaging.Lanczos)
	fmt.Println("resized: ", len(anim.Frames), "frames,", anim.Bounds().Dx(), "x", anim.Bounds().Dy())

	var out bytes.Buffer
	if err := anim.EncodeAsPNG(&out); err != nil {
		log.Fatal(err)
	}
	again, _, err := imaging.DecodeAll(&out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("as APNG: ", len(again.Frames), "frames,", again.Bounds().Dx(), "x", again.Bounds().Dy(), ", format", again.Metadata.Format)
}
