package main

import (
	"fmt"
	"image/color"

	"github.com/fogleman/gg"
)

func main() {
	dc := gg.NewContext(100, 100)
	g := gg.NewConicGradient(50, 50, 0)
	g.AddColorStop(0, color.Black)
	g.AddColorStop(1, color.White)
	dc.SetFillStyle(g)
	dc.DrawRectangle(0, 0, 100, 100)
	dc.Fill()
	fmt.Println("drew a conic gradient")
}
