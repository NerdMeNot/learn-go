package main

import (
	"fmt"
	"image/color"

	"github.com/fogleman/gg"
)

func main() {
	for _, y := range []float64{3, 3.5} {
		dc := gg.NewContext(8, 6)
		dc.SetRGB(1, 1, 1)
		dc.Clear()
		dc.SetRGB(0, 0, 0)
		dc.SetLineWidth(1)
		dc.DrawLine(0, y, 8, y)
		dc.Stroke()

		fmt.Printf("a 1 pixel wide black line at y=%v, grey level of each pixel row:\n", y)
		for row := 0; row < 6; row++ {
			grey := color.GrayModel.Convert(dc.Image().At(4, row)).(color.Gray)
			fmt.Printf("  row %d: %3d\n", row, grey.Y)
		}
	}
}
