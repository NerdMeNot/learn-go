package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/png" // imported only for its init, which registers the PNG decoder
)

// A 1x1 PNG image.
const pixel = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAAAAAA6fptVAAAACklEQVR4nGNgAAAAAgABSK+kcQAAAABJRU5ErkJggg=="

func main() {
	data, _ := base64.StdEncoding.DecodeString(pixel)
	img, format, err := image.Decode(bytes.NewReader(data))
	fmt.Println("format:", format, "error:", err)
	fmt.Println("size:", img.Bounds().Dx(), "x", img.Bounds().Dy())
}
