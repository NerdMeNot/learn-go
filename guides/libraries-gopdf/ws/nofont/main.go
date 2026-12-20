package main

import (
	"fmt"

	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/goregular"
)

func main() {
	doc := gopdf.GoPdf{}
	doc.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	doc.AddPage()

	fmt.Println("SetFont before the font is added:", doc.SetFont("go", "", 12))
	fmt.Println("AddTTFFontData:", doc.AddTTFFontData("go", goregular.TTF))

	fmt.Println("Now write some text. The font is added, but never chosen.")
	err := doc.Cell(nil, "Hello")
	fmt.Println("Cell returned:", err)
}
