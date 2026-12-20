package main

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
	"github.com/yeqown/go-qrcode/writer/standard/shapes"

	"example.com/qr/readback"
)

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

func try(name string, opts ...standard.ImageOption) {
	qrc, err := qrcode.New("https://go.dev/doc")
	if err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	opts = append(opts, standard.WithBuiltinImageEncoder(standard.PNG_FORMAT))
	if err := qrc.Save(standard.NewWithWriter(nopCloser{&buf}, opts...)); err != nil {
		panic(err)
	}
	text, err := readback.Decode(buf.Bytes())
	if err != nil {
		fmt.Printf("%-34s not readable (%v)\n", name, err)
		return
	}
	fmt.Printf("%-34s reads %q\n", name, text)
}

func main() {
	try("black on white")
	try("navy on cream", standard.WithFgColorRGBHex("#1a4d8f"), standard.WithBgColorRGBHex("#fff7e6"))
	try("light grey on white", standard.WithFgColorRGBHex("#cccccc"))
	try("yellow on white", standard.WithFgColorRGBHex("#e6c200"))
	try("white on black", standard.WithFgColorRGBHex("#ffffff"), standard.WithBgColorRGBHex("#000000"))
	try("red on green", standard.WithFgColor(color.RGBA{R: 255, A: 255}), standard.WithBgColor(color.RGBA{G: 255, A: 255}))
	try("WithCircleShape", standard.WithCircleShape())
	try("circles, square finders", standard.WithCustomShape(shapes.Assemble(shapes.SquareFinder(), shapes.CircleBlocks(1))))
}
