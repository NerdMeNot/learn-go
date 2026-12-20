// Pictures that an 8x8 grid cannot tell apart: a black square and a white one,
// then the same icon on a transparent, a white and a black background.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/corona10/goimagehash"
)

func main() {
	black := fill(color.RGBA{0, 0, 0, 255})
	white := fill(color.RGBA{255, 255, 255, 255})
	compare("black vs white", black, white)

	icon := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			if math.Hypot(float64(x-100), float64(y-100)) < 60 {
				icon.SetNRGBA(x, y, color.NRGBA{200, 30, 30, 255})
			}
		}
	}
	onWhite := image.NewRGBA(icon.Bounds())
	draw.Draw(onWhite, onWhite.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(onWhite, onWhite.Bounds(), icon, image.Point{}, draw.Over)
	onBlack := image.NewRGBA(icon.Bounds())
	draw.Draw(onBlack, onBlack.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(onBlack, onBlack.Bounds(), icon, image.Point{}, draw.Over)

	fmt.Println()
	compare("icon on white vs icon on black", onWhite, onBlack)
	compare("icon on transparent vs on black", icon, onBlack)
	compare("icon on transparent vs on white", icon, onWhite)
}

func fill(c color.RGBA) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func compare(label string, a, b image.Image) {
	ha, _ := goimagehash.AverageHash(a)
	hb, _ := goimagehash.AverageHash(b)
	da, _ := goimagehash.DifferenceHash(a)
	db, _ := goimagehash.DifferenceHash(b)
	pa, _ := goimagehash.PerceptionHash(a)
	pb, _ := goimagehash.PerceptionHash(b)
	x, _ := ha.Distance(hb)
	y, _ := da.Distance(db)
	z, _ := pa.Distance(pb)
	fmt.Printf("%-33s average %2d  difference %2d  perception %2d\n", label, x, y, z)
}
