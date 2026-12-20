package main

import (
	"errors"
	"fmt"
	"image"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func try(reader gozxing.Reader, img image.Image) (string, error) {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	result, err := reader.Decode(bmp, nil)
	if err != nil {
		return "", err
	}
	return result.GetText(), nil
}

func main() {
	// The size you ask for is a minimum.
	for _, size := range []int{0, 10, 200} {
		m, err := qrcode.NewQRCodeWriter().Encode("https://go.dev", gozxing.BarcodeFormat_QR_CODE, size, size, nil)
		check(err)
		fmt.Printf("asked for %3d, got %dx%d\n", size, m.GetWidth(), m.GetHeight())
	}

	// There is no reader that tries every format. Pick one, or try them in turn.
	qr, err := qrcode.NewQRCodeWriter().Encode("hello", gozxing.BarcodeFormat_QR_CODE, 0, 0, nil)
	check(err)
	c128, err := oned.NewCode128Writer().Encode("hello", gozxing.BarcodeFormat_CODE_128, 200, 50, nil)
	check(err)
	ean, err := oned.NewEAN13Writer().Encode("590123412345", gozxing.BarcodeFormat_EAN_13, 200, 50, nil)
	check(err)
	readers := []struct {
		name   string
		reader gozxing.Reader
	}{
		{"QR", qrcode.NewQRCodeReader()},
		{"Code 128", oned.NewCode128Reader()},
		{"EAN-13", oned.NewEAN13Reader()},
	}
	images := []struct {
		name string
		img  image.Image
	}{{"QR picture", qr}, {"Code 128 picture", c128}, {"EAN-13 picture", ean}}
	for _, i := range images {
		fmt.Printf("%-17s", i.name)
		for _, r := range readers {
			text, err := try(r.reader, i.img)
			if err != nil {
				text = "-"
			}
			fmt.Printf(" | %s: %-14s", r.name, text)
		}
		fmt.Println()
	}

	// When nothing is found, the error is a type, with a short message.
	_, err = try(qrcode.NewQRCodeReader(), image.NewGray(image.Rect(0, 0, 100, 100)))
	var notFound gozxing.NotFoundException
	fmt.Printf("blank picture: %v (is NotFoundException: %v)\n", err, errors.As(err, &notFound))

	// Text goes in as UTF-8.
	m, err := qrcode.NewQRCodeWriter().Encode("héllo ☕ 日本", gozxing.BarcodeFormat_QR_CODE, 0, 0, nil)
	check(err)
	text, err := try(qrcode.NewQRCodeReader(), m)
	check(err)
	fmt.Println("round trip:", text)
}
