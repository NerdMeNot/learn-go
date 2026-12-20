package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func decode(src gozxing.LuminanceSource, hints map[gozxing.DecodeHintType]interface{}) string {
	bmp, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(src))
	check(err)
	result, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
	if err != nil {
		return "error: " + err.Error()
	}
	return result.GetText()
}

func main() {
	m, err := qrcode.NewQRCodeWriter().Encode("https://go.dev/learn", gozxing.BarcodeFormat_QR_CODE, 0, 0, nil)
	check(err)

	// The same code, drawn for a dark theme: white modules on a black background.
	dark := image.NewGray(image.Rect(0, 0, m.GetWidth(), m.GetHeight()))
	for y := 0; y < m.GetHeight(); y++ {
		for x := 0; x < m.GetWidth(); x++ {
			if m.Get(x, y) {
				dark.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	src := gozxing.NewLuminanceSourceFromImage(dark)

	fmt.Println("as it is:         ", decode(src, nil))
	fmt.Println("TRY_HARDER:       ", decode(src, map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}))
	fmt.Println("ALSO_INVERTED:    ", decode(src, map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_ALSO_INVERTED: true}))
	fmt.Println("src.Invert():     ", decode(src.Invert(), nil))
}
