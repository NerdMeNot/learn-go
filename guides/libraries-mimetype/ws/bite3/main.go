package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"io"

	"github.com/gabriel-vasile/mimetype"

	"example.com/mimetype/pics"
)

func main() {
	// Stands in for an upload: a reader you can only read once.
	upload := io.NopCloser(bytes.NewReader(pics.PNG()))

	mt, err := mimetype.DetectReader(upload)
	fmt.Println("detected:", mt, err)

	_, format, err := image.DecodeConfig(upload)
	fmt.Printf("decoding what's left: %q, %v\n", format, err)

	// The same, with the bytes you read put back in front.
	upload = io.NopCloser(bytes.NewReader(pics.PNG()))
	var head bytes.Buffer
	mt, err = mimetype.DetectReader(io.TeeReader(upload, &head))
	fmt.Println("detected:", mt, err)

	whole := io.MultiReader(&head, upload)
	cfg, format, err := image.DecodeConfig(whole)
	fmt.Printf("decoding head+rest: %q, %dx%d, %v\n", format, cfg.Width, cfg.Height, err)
}
