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

// onCard draws the QR code at 4 pixels a module on a dark grey card.
func onCard(m *gozxing.BitMatrix) image.Image {
	const scale, pad = 4, 20
	card := image.NewGray(image.Rect(0, 0, m.GetWidth()*scale+2*pad, m.GetHeight()*scale+2*pad))
	for i := range card.Pix {
		card.Pix[i] = 30
	}
	for y := 0; y < m.GetHeight()*scale; y++ {
		for x := 0; x < m.GetWidth()*scale; x++ {
			shade := uint8(255)
			if m.Get(x/scale, y/scale) {
				shade = 0
			}
			card.SetGray(x+pad, y+pad, color.Gray{Y: shade})
		}
	}
	return card
}

func main() {
	for _, margin := range []int{0, 1, 2, 4} {
		hints := map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: margin}
		m, err := qrcode.NewQRCodeWriter().Encode("https://go.dev/learn", gozxing.BarcodeFormat_QR_CODE, 0, 0, hints)
		check(err)
		bmp, err := gozxing.NewBinaryBitmapFromImage(onCard(m))
		check(err)
		result, err := qrcode.NewQRCodeReader().Decode(bmp, nil)
		if err != nil {
			fmt.Printf("light border of %d modules: %v\n", margin, err)
			continue
		}
		fmt.Printf("light border of %d modules: %s\n", margin, result.GetText())
	}
}
