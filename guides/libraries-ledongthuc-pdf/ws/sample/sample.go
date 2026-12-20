// Package sample builds the small PDFs the programs read, so there is no file to download.
// The PDFs are made with gopdf and go-pdf/fpdf, two libraries that write PDFs.
package sample

import (
	"bytes"
	"image"
	"image/color"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/goregular"
)

var rows = [][]string{
	{"Item", "Qty", "Price"},
	{"Desk lamp", "2", "18.50"},
	{"Notebook", "10", "3.20"},
}

// Invoice is a title, a three-column table and a total, written with gopdf and an embedded TrueType font.
func Invoice() []byte {
	g := newDoc(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	text(g, 50, 60, "Invoice 1042", 20)
	for i, row := range rows {
		for j, cell := range row {
			text(g, 50+float64(j)*150, 120+float64(i)*24, cell, 14)
		}
	}
	text(g, 350, 220, "Total 69.00", 14)
	return write(g)
}

// InvoiceCore is the same page written with go-pdf/fpdf and the built-in Helvetica font.
func InvoiceCore() []byte {
	f := fpdf.New("P", "pt", "A4", "")
	f.AddPage()
	f.SetFont("Helvetica", "", 20)
	f.Text(50, 60, "Invoice 1042")
	f.SetFont("Helvetica", "", 14)
	for i, row := range rows {
		for j, cell := range row {
			f.Text(50+float64(j)*150, 120+float64(i)*24, cell)
		}
	}
	f.Text(350, 220, "Total 69.00")
	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// Locked is a one-line PDF that needs the password "secret" to open.
func Locked() []byte {
	g := newDoc(gopdf.Config{
		PageSize: *gopdf.PageSizeA4,
		Protection: gopdf.PDFProtectionConfig{
			UseProtection: true,
			Permissions:   gopdf.PermissionsPrint,
			OwnerPass:     []byte("owner"),
			UserPass:      []byte("secret"),
		},
	})
	text(g, 50, 60, "Salary review", 14)
	return write(g)
}

// Scan stands in for a scanned page: a PDF whose only content is a picture.
func Scan() []byte {
	img := image.NewGray(image.Rect(0, 0, 200, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 200; x++ {
			img.SetGray(x, y, color.Gray{Y: uint8(x + y)})
		}
	}
	g := newDoc(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	if err := g.ImageFrom(img, 50, 60, nil); err != nil {
		panic(err)
	}
	return write(g)
}

// Damaged is a one-word PDF in which the operator that draws the word has
// two operands instead of one. The bytes are swapped for the same number of
// bytes, so the file's offsets still match.
func Damaged() []byte {
	g := newDoc(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	g.SetNoCompression()
	text(g, 50, 60, "Item", 14)
	data := write(g)
	good := "[<002C005700480050>] TJ"
	bad := "<002C0057> <0048> Tj"
	bad += strings.Repeat(" ", len(good)-len(bad)) // same length, so the offsets in the file still match
	if !bytes.Contains(data, []byte(good)) {
		panic("gopdf wrote the text differently")
	}
	return bytes.Replace(data, []byte(good), []byte(bad), 1)
}

func newDoc(cfg gopdf.Config) *gopdf.GoPdf {
	g := &gopdf.GoPdf{}
	g.Start(cfg)
	g.AddPage()
	if err := g.AddTTFFontData("go", goregular.TTF); err != nil {
		panic(err)
	}
	return g
}

func text(g *gopdf.GoPdf, x, y float64, s string, size float64) {
	if err := g.SetFont("go", "", size); err != nil {
		panic(err)
	}
	g.SetXY(x, y)
	if err := g.Cell(nil, s); err != nil {
		panic(err)
	}
}

func write(g *gopdf.GoPdf) []byte {
	var buf bytes.Buffer
	if _, err := g.WriteTo(&buf); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
