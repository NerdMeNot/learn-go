package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"log"

	"github.com/ledongthuc/pdf"
	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/goregular"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	doc := gopdf.GoPdf{}
	doc.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	doc.AddPage()

	// gopdf has no built-in fonts: you hand it a TrueType font.
	check(doc.AddTTFFontData("go", goregular.TTF))
	check(doc.SetFont("go", "", 20))

	doc.SetXY(50, 60)
	check(doc.Cell(nil, "Receipt no. 1042"))
	doc.Line(50, 95, 545, 95)

	check(doc.SetFont("go", "", 12))
	lines := []string{
		"Zażółć gęślą jaźń: 2 × lamp",
		"Ελληνικά: 1 × λάμπα",
		"Привет: 3 × лампа",
	}
	y := 110.0
	for _, line := range lines {
		doc.SetXY(50, y)
		check(doc.Cell(nil, line))
		y += 20
	}

	// An image straight from memory: a 120 × 40 gradient.
	img := image.NewRGBA(image.Rect(0, 0, 120, 40))
	for x := 0; x < 120; x++ {
		for row := 0; row < 40; row++ {
			img.Set(x, row, color.RGBA{R: uint8(x * 2), G: 120, B: 200, A: 255})
		}
	}
	check(doc.ImageFrom(img, 50, 190, &gopdf.Rect{W: 120, H: 40}))

	data, err := doc.GetBytesPdfReturnErr()
	check(err)
	fmt.Printf("starts with %q, page is %.2f x %.2f points\n",
		data[:8], gopdf.PageSizeA4.W, gopdf.PageSizeA4.H)

	// Read it back with a different library to see what is really in there.
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	check(err)
	text, err := r.Page(1).GetPlainText(nil)
	check(err)
	fmt.Printf("%d page, text: %q\n", r.NumPage(), text)
}
