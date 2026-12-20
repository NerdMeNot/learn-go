package main

import (
	"fmt"

	"github.com/fogleman/gg"
)

func main() {
	for _, y := range []float64{0, 13} {
		dc := gg.NewContext(60, 20)
		dc.SetRGB(0, 0, 0)
		dc.DrawString("Hello", 2, y)

		inked := 0
		img := dc.Image()
		for py := 0; py < 20; py++ {
			for px := 0; px < 60; px++ {
				if _, _, _, a := img.At(px, py).RGBA(); a > 0 {
					inked++
				}
			}
		}
		fmt.Printf("DrawString(\"Hello\", 2, %v): %d pixels drawn\n", y, inked)
	}
}
