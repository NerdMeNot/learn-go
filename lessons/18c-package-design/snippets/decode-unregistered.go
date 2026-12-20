package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
)

// A 1x1 PNG image.
const pixel = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAAAAAA6fptVAAAACklEQVR4nGNgAAAAAgABSK+kcQAAAABJRU5ErkJggg=="

func main() {
	data, _ := base64.StdEncoding.DecodeString(pixel)
	_, format, err := image.Decode(bytes.NewReader(data))
	fmt.Println("format:", format, "error:", err)
}
