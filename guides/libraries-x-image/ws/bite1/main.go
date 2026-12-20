package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
)

//go:embed photo.b64
var photoB64 string

func main() {
	photo, err := base64.StdEncoding.DecodeString(photoB64)
	if err != nil {
		log.Fatal(err)
	}
	_, format, err := image.Decode(bytes.NewReader(photo))
	fmt.Printf("format %q, error: %v\n", format, err)
}
