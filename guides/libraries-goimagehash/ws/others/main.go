// Two other modules from the same neighbourhood, on the same pictures:
// imagemeta's imagehash package (PDQ, which takes any size) and mimetype.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"

	"example.com/imghash/scene"
	"github.com/evanoberholster/imagemeta/imagehash"
	"github.com/gabriel-vasile/mimetype"
)

func main() {
	big := scene.Render(scene.Harbour, 1200, 800)
	base, quality, err := imagehash.NewPDQ256WithQuality(big)
	if err != nil {
		panic(err)
	}
	fmt.Println("original PDQ:", base, "quality", quality)

	variants := []struct {
		name string
		img  image.Image
	}{
		{"thumbnail", scene.Render(scene.Harbour, 240, 160)},
		{"squashed", scene.Recompress(big, 5)},
		{"brighter", scene.Brighter(big, 40)},
		{"watermarked", scene.Watermark(big)},
		{"cropped", scene.Crop(big)},
		{"night", scene.Render(scene.Night, 1200, 800)},
	}
	for _, v := range variants {
		h, q, err := imagehash.NewPDQ256WithQuality(v.img)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-12s distance %3d  quality %3d\n", v.name, base.Distance(h), q)
	}
	fmt.Println("PDQMatchThreshold:", imagehash.PDQMatchThreshold)
	fmt.Println("PDQQualityThreshold:", imagehash.PDQQualityThreshold)

	var buf bytes.Buffer
	jpeg.Encode(&buf, big, nil)
	kind := mimetype.Detect(buf.Bytes())
	fmt.Println("bytes of a JPEG, whatever the file is called:", kind.String(), kind.Extension())
}
