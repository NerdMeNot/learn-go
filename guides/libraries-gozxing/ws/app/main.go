package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// read decodes whatever is in img with the given reader.
func read(reader gozxing.Reader, img image.Image) (*gozxing.Result, error) {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return nil, err
	}
	return reader.Decode(bmp, nil)
}

func main() {
	// A very small QR code, drawn as text so you can see what a BitMatrix is.
	hints := map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: 1}
	tiny, err := qrcode.NewQRCodeWriter().Encode("go.dev", gozxing.BarcodeFormat_QR_CODE, 0, 0, hints)
	check(err)
	fmt.Printf("%dx%d modules:\n%s\n", tiny.GetWidth(), tiny.GetHeight(), tiny.ToString("##", "  "))

	// Make a real one. The result is also an image.Image, so png.Encode takes it directly.
	matrix, err := qrcode.NewQRCodeWriter().Encode("https://go.dev/learn", gozxing.BarcodeFormat_QR_CODE, 200, 200, nil)
	check(err)
	var file bytes.Buffer // stands in for qr.png
	check(png.Encode(&file, matrix))
	fmt.Printf("QR code: %dx%d pixels, %d bytes of PNG\n", matrix.GetWidth(), matrix.GetHeight(), file.Len())

	// Read it back, the way you would a picture somebody uploaded.
	img, _, err := image.Decode(&file)
	check(err)
	result, err := read(qrcode.NewQRCodeReader(), img)
	check(err)
	fmt.Printf("read back: %q (%s)\n", result.GetText(), result.GetBarcodeFormat())

	// A Code 128 barcode, which is the kind with stripes.
	stripes, err := oned.NewCode128Writer().Encode("Hello, Gophers!", gozxing.BarcodeFormat_CODE_128, 250, 50, nil)
	check(err)
	result, err = read(oned.NewCode128Reader(), stripes)
	check(err)
	fmt.Printf("read back: %q (%s)\n", result.GetText(), result.GetBarcodeFormat())

	// An EAN-13 (the shop kind). Give it 12 digits and it works out the 13th.
	ean, err := oned.NewEAN13Writer().Encode("590123412345", gozxing.BarcodeFormat_EAN_13, 200, 60, nil)
	check(err)
	result, err = read(oned.NewEAN13Reader(), ean)
	check(err)
	fmt.Printf("read back: %q (%s)\n", result.GetText(), result.GetBarcodeFormat())
}
