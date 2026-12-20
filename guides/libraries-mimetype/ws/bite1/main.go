package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"

	"github.com/gabriel-vasile/mimetype"

	"example.com/mimetype/pics"
)

func main() {
	whole := pics.PNG()

	cases := []struct {
		name string
		data []byte
	}{
		{"a whole PNG", whole},
		{"the first 30 bytes of it", whole[:30]},
		{"8 bytes: just the signature", whole[:8]},
		{"the signature, then junk", append(append([]byte{}, whole[:8]...), "this is not a picture"...)},
	}

	for _, c := range cases {
		mt := mimetype.Detect(c.data)
		_, format, err := image.DecodeConfig(bytes.NewReader(c.data))
		fmt.Printf("%-30s mimetype: %-10s decoder: %q, %v\n", c.name, mt, format, err)
	}
}
