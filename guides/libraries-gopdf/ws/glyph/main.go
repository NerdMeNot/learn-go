package main

import (
	"bytes"
	"fmt"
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

// render writes one line of text with the given font options and reads it back.
func render(label string, opt *gopdf.TtfOption) {
	doc := gopdf.GoPdf{}
	doc.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	doc.AddPage()
	if opt == nil {
		check(doc.AddTTFFontData("go", goregular.TTF))
	} else {
		check(doc.AddTTFFontDataWithOption("go", goregular.TTF, *opt))
	}
	check(doc.SetFont("go", "", 14))

	has, _ := doc.IsCurrFontContainGlyph('好')
	doc.SetXY(50, 60)
	err := doc.Cell(nil, "Hello 你好!")

	data, werr := doc.GetBytesPdfReturnErr()
	check(werr)
	r, rerr := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	check(rerr)
	text, terr := r.Page(1).GetPlainText(nil)
	check(terr)
	fmt.Printf("%-26s font has 好: %-5v Cell returned: %v, text in the PDF: %q\n", label, has, err, text)
}

func main() {
	render("AddTTFFontData:", nil)

	var missing []rune
	render("with our own options:", &gopdf.TtfOption{
		OnGlyphNotFound:           func(r rune) { missing = append(missing, r) },
		OnGlyphNotFoundSubstitute: func(r rune) rune { return '?' },
	})
	fmt.Printf("OnGlyphNotFound was called for %q\n", string(missing))
}
