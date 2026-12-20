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

	// Sample the grey level at four points around the centre.
	points := []struct {
		name string
		x, y int
	}{{"right of centre", 90, 50}, {"below", 50, 90}, {"left", 10, 50}, {"above", 50, 10}}
	for _, p := range points {
		grey := color.GrayModel.Convert(dc.Image().At(p.x, p.y)).(color.Gray)
		fmt.Printf("%-16s grey %3d\n", p.name, grey.Y)
	}
}
