package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

func save(qrc *qrcode.QRCode, name string, opts ...standard.ImageOption) []byte {
	w, err := standard.New(name, opts...)
	if err != nil {
		panic(err)
	}
	if err := qrc.Save(w); err != nil {
		panic(err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}

// corner is the colour of the top left pixel, which is border, not code.
func corner(data []byte) string {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	r, g, b, a := img.At(0, 0).RGBA()
	return fmt.Sprintf("r=%d g=%d b=%d alpha=%d", r>>8, g>>8, b>>8, a>>8)
}

func main() {
	qrc, err := qrcode.New("https://go.dev/doc")
	if err != nil {
		panic(err)
	}

	data := save(qrc, "badge.png")
	fmt.Println("badge.png                     is", http.DetectContentType(data))

	data = save(qrc, "badge2.png", standard.WithBuiltinImageEncoder(standard.PNG_FORMAT))
	fmt.Println("badge2.png, PNG asked for     is", http.DetectContentType(data))

	fmt.Println()
	fmt.Println("transparent background, then the top left pixel:")
	data = save(qrc, "clear.jpg", standard.WithBgTransparent())
	fmt.Println("  JPEG (the default):", corner(data))
	data = save(qrc, "clear.png", standard.WithBgTransparent(), standard.WithBuiltinImageEncoder(standard.PNG_FORMAT))
	fmt.Println("  PNG:               ", corner(data))
}
