// Package pics makes tiny sample images in memory, so every program on the
// page runs with nothing to download.
package pics

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
)

func square() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 40, B: 40, A: 255})
		}
	}
	return img
}

// PNG is an 8x8 red square, encoded by image/png.
func PNG() []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, square()); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// JPEG is the same square, encoded by image/jpeg.
func JPEG() []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, square(), nil); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// GIF is the same square, encoded by image/gif.
func GIF() []byte {
	var b bytes.Buffer
	if err := gif.Encode(&b, square(), nil); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// APNG is the PNG above with an acTL chunk added right after the header
// chunk. That chunk is what marks an animated PNG. It still holds one frame:
// this is a stand-in with the right marker, not a real animation.
func APNG() []byte {
	p := PNG()
	data := make([]byte, 8)
	binary.BigEndian.PutUint32(data[0:], 1) // number of frames
	binary.BigEndian.PutUint32(data[4:], 0) // loop forever
	chunk := make([]byte, 0, 20)
	chunk = binary.BigEndian.AppendUint32(chunk, uint32(len(data)))
	chunk = append(chunk, "acTL"...)
	chunk = append(chunk, data...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))

	const afterIHDR = 8 + 25 // 8-byte signature, then the 25-byte IHDR chunk
	out := append([]byte{}, p[:afterIHDR]...)
	out = append(out, chunk...)
	return append(out, p[afterIHDR:]...)
}

// HEICStart is only the first 24 bytes of a HEIC file: a "ftyp" box whose
// major brand is "heic". It is enough for a signature check and nothing
// else, so no decoder can read it.
func HEICStart() []byte {
	return []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic")
}
