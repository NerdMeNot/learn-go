package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"log"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/qr"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
	zqr "github.com/makiuchi-d/gozxing/qrcode"
)

// roundTrip saves a barcode as PNG bytes and decodes them again, as a file on disk would be.
func roundTrip(bc barcode.Barcode, w, h int) image.Image {
	scaled, err := barcode.Scale(bc, w, h)
	if err != nil {
		log.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, scaled); err != nil {
		log.Fatal(err)
	}
	img, err := png.Decode(&buf)
	if err != nil {
		log.Fatal(err)
	}
	return img
}

func scan(r gozxing.Reader, img image.Image) string {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		log.Fatal(err)
	}
	res, err := r.Decode(bmp, nil)
	if err != nil {
		return "error: " + err.Error()
	}
	return fmt.Sprintf("%q", res.GetText())
}

func main() {
	for _, text := range []string{"https://example.com/tickets/12345", "Zürich ✓ café", ""} {
		code, err := qr.Encode(text, qr.M, qr.Auto)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("QR     %q -> %s\n", text, scan(zqr.NewQRCodeReader(), roundTrip(code, 200, 200)))
	}

	label, err := code128.Encode("ORDER-10432")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Code128 %q -> %s\n", label.Content(), scan(oned.NewCode128Reader(), roundTrip(label, 400, 100)))
}
