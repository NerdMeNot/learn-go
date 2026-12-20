package main

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"

	"github.com/anthonynsimon/bild/imgio"
)

// A 1x1 GIF, as base64, so this program does not import image/gif itself.
const tinyGIF = "R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"

func main() {
	dir, _ := os.MkdirTemp("", "bild")
	defer os.RemoveAll(dir)

	data, _ := base64.StdEncoding.DecodeString(tinyGIF)
	gifPath := filepath.Join(dir, "logo.gif")
	os.WriteFile(gifPath, data, 0o644)
	_, err := imgio.Open(gifPath)
	fmt.Println("open a GIF:", err)

	// A PNG whose left half is a solid colour and whose right half is see-through.
	logo := image.NewRGBA(image.Rect(0, 0, 64, 16))
	solid := image.NewUniform(color.RGBA{200, 30, 30, 255})
	draw.Draw(logo, image.Rect(0, 0, 32, 16), solid, image.Point{}, draw.Src)
	imgio.Save(filepath.Join(dir, "logo.png"), logo, imgio.PNGEncoder())

	read := func(name string) color.RGBA {
		img, err := imgio.Open(filepath.Join(dir, name))
		if err != nil {
			fmt.Println(err)
			return color.RGBA{}
		}
		return color.RGBAModel.Convert(img.At(56, 8)).(color.RGBA)
	}

	png, _ := imgio.Open(filepath.Join(dir, "logo.png"))
	imgio.Save(filepath.Join(dir, "plain.jpg"), png, imgio.JPEGEncoder(90))

	// The same logo, drawn onto white first.
	onWhite := image.NewRGBA(png.Bounds())
	draw.Draw(onWhite, onWhite.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(onWhite, onWhite.Bounds(), png, image.Point{}, draw.Over)
	imgio.Save(filepath.Join(dir, "white.jpg"), onWhite, imgio.JPEGEncoder(90))

	fmt.Println("see-through pixel in the PNG:        ", read("logo.png"))
	fmt.Println("see-through pixel after PNG to JPEG: ", read("plain.jpg"))
	fmt.Println("same pixel, white background first:  ", read("white.jpg"))
}
