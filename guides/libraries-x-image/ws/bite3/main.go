package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"runtime"

	_ "golang.org/x/image/bmp"
)

// header builds the 54 bytes that start a 24-bit BMP, and nothing after them.
func header(w, h uint32) []byte {
	b := make([]byte, 54)
	copy(b, "BM")
	binary.LittleEndian.PutUint32(b[10:], 54) // where the pixels start
	binary.LittleEndian.PutUint32(b[14:], 40) // size of this header
	binary.LittleEndian.PutUint32(b[18:], w)  // width
	binary.LittleEndian.PutUint32(b[22:], h)  // height
	binary.LittleEndian.PutUint16(b[26:], 1)  // planes
	binary.LittleEndian.PutUint16(b[28:], 24) // bits per pixel
	return b
}

func allocated() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.TotalAlloc
}

func main() {
	file := header(8000, 8000)
	fmt.Printf("the file is %d bytes long\n", len(file))

	cfg, format, err := image.DecodeConfig(bytes.NewReader(file))
	fmt.Printf("DecodeConfig: %s, %d x %d, error: %v\n", format, cfg.Width, cfg.Height, err)

	before := allocated()
	_, _, err = image.Decode(bytes.NewReader(file))
	fmt.Printf("Decode: error: %v, memory allocated on the way: %d MB\n\n", err, (allocated()-before)>>20)

	// The check the README asks for: look at the header first.
	const maxPixels = 25_000_000
	if cfg.Width*cfg.Height > maxPixels {
		fmt.Printf("refused: %d pixels is more than the %d we allow\n", cfg.Width*cfg.Height, maxPixels)
	}
}
