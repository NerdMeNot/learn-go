package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"net/http"
	"strings"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
	"github.com/yeqown/go-qrcode/writer/standard/shapes"

	"example.com/qr/readback"
)

// textWriter is our own qrcode.Writer: it prints the matrix as text.
type textWriter struct{ sb *strings.Builder }

func (w textWriter) Write(mat qrcode.Matrix) error {
	// Light blocks for the background, spaces for the dark modules,
	// because our terminal is dark.
	quiet := strings.Repeat("██", mat.Width()+4)
	w.sb.WriteString(quiet + "\n" + quiet + "\n")
	for y := 0; y < mat.Height(); y++ {
		w.sb.WriteString("████")
		for x := 0; x < mat.Width(); x++ {
			w.sb.WriteString(map[bool]string{true: "  ", false: "██"}[mat.Bitmap()[y][x]])
		}
		w.sb.WriteString("████\n")
	}
	w.sb.WriteString(quiet + "\n" + quiet + "\n")
	return nil
}

func (w textWriter) Close() error { return nil }

// nopCloser lets a bytes.Buffer be the io.WriteCloser the standard writer wants.
type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

// logo is an orange 80x80 square, standing in for your company's mark.
func logo() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 80, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			img.Set(x, y, color.RGBA{R: 0xf2, G: 0x7a, B: 0x1a, A: 0xff})
		}
	}
	return img
}

func main() {
	const url = "https://go.dev/doc"

	qrc, err := qrcode.New(url)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d x %d modules\n\n", qrc.Dimension(), qrc.Dimension())

	// 1. Our own writer.
	var sb strings.Builder
	if err := qrc.Save(textWriter{&sb}); err != nil {
		panic(err)
	}
	fmt.Print(sb.String())

	// 2. The standard writer: colours, round modules, a logo, PNG.
	var buf bytes.Buffer
	w := standard.NewWithWriter(nopCloser{&buf},
		standard.WithBuiltinImageEncoder(standard.PNG_FORMAT),
		standard.WithFgColorRGBHex("#1a4d8f"),
		standard.WithBgColorRGBHex("#fff7e6"),
		standard.WithCustomShape(shapes.Assemble(shapes.SquareFinder(), shapes.CircleBlocks(1))),
		standard.WithLogoImage(logo()),
	)
	if err := qrc.Save(w); err != nil {
		panic(err)
	}
	fmt.Printf("\nstyled image: %d bytes of %s\n", buf.Len(), http.DetectContentType(buf.Bytes()))

	// 3. Read it back with gozxing, a different library.
	text, err := readback.Decode(buf.Bytes())
	fmt.Printf("read back: %q, error: %v\n", text, err)
}
