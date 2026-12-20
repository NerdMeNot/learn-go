package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"

	"example.com/qr/readback"
)

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

// square is a solid orange logo, side pixels wide.
func square(side int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			img.Set(x, y, color.RGBA{R: 0xf2, G: 0x7a, B: 0x1a, A: 0xff})
		}
	}
	return img
}

// try draws a code with a logo that is 1/fraction of the image's width and
// reads it back. The default limit is 1/5, so a bigger logo needs
// WithLogoSizeMultiplier.
func try(name string, level qrcode.EncodeOption, fraction int, opts ...standard.ImageOption) {
	qrc, err := qrcode.NewWith("https://go.dev/doc", level)
	if err != nil {
		panic(err)
	}
	// 20 pixels per module and a 40 pixel border on every side are the defaults.
	width := qrc.Dimension()*20 + 80
	var buf bytes.Buffer
	opts = append(opts,
		standard.WithBuiltinImageEncoder(standard.PNG_FORMAT),
		standard.WithLogoImage(square(width/fraction)),
	)
	if err := qrc.Save(standard.NewWithWriter(nopCloser{&buf}, opts...)); err != nil {
		panic(err)
	}
	text, err := readback.Decode(buf.Bytes())
	if err != nil {
		fmt.Printf("%-26s logo 1/%d of the width: not readable\n", name, fraction)
		return
	}
	fmt.Printf("%-26s logo 1/%d of the width: reads %q\n", name, fraction, text)
}

func main() {
	low := qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionLow)
	medium := qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionMedium)
	quart := qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionQuart)
	highest := qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionHighest)

	try("low (7%)", low, 5)
	try("medium (15%)", medium, 5)
	try("quart (25%, the default)", quart, 5)
	try("highest (30%)", highest, 5)

	fmt.Println()
	more := standard.WithLogoSizeMultiplier(3)
	try("quart, multiplier 3", quart, 3, more)
	try("highest, multiplier 3", highest, 3, more)

	fmt.Println()
	// A logo over the default limit is not drawn, and Save still returns nil.
	try("quart, no multiplier", quart, 3)
}
