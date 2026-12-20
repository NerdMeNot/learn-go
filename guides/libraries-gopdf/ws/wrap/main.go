package main

import (
	"fmt"
	"log"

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
	check(doc.AddTTFFontData("go", goregular.TTF))
	check(doc.SetFont("go", "", 12))

	text := "Quarterly report for the packaging department, including all returns and exchanges since the spring, plus all of the autumn deliveries"

	// 1. Cell does not wrap.
	width, err := doc.MeasureTextWidth(text)
	check(err)
	doc.SetXY(50, 60)
	err = doc.Cell(nil, text)
	fmt.Printf("page is %.0f wide, the text is %.0f wide, Cell returned %v\n",
		gopdf.PageSizeA4.W, width, err)
	fmt.Printf("after Cell: x=%.0f y=%.0f\n", doc.GetX(), doc.GetY())

	// 2. Splitting for a 200-point column.
	plain, err := doc.SplitText(text, 200)
	check(err)
	fmt.Println("\nSplitText, 200 wide:")
	for _, l := range plain {
		fmt.Printf("  %q\n", l)
	}
	wrapped, err := doc.SplitTextWithWordWrap(text, 200)
	check(err)
	fmt.Println("SplitTextWithWordWrap, 200 wide:")
	for _, l := range wrapped {
		fmt.Printf("  %q\n", l)
	}

	// 3. MultiCell into a box that is too short.
	lineHeight, err := doc.MeasureCellHeightByText("A")
	check(err)
	doc.SetXY(50, 100)
	check(doc.MultiCell(&gopdf.Rect{W: 200, H: 30}, text))
	fmt.Printf("\nMultiCell, 200 x 30 box: the text needs %d lines, y moved by %.0f, which is %.0f lines of %.1f\n",
		len(plain), doc.GetY()-100, (doc.GetY()-100)/lineHeight, lineHeight)
}
