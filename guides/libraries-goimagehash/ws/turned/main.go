// The same picture turned a quarter, and flipped left to right.
package main

import (
	"fmt"
	"image"

	"example.com/imghash/scene"
	"github.com/corona10/goimagehash"
)

func main() {
	img := scene.Render(scene.Harbour, 600, 600)
	for _, v := range []struct {
		name string
		img  image.Image
	}{
		{"same picture", img},
		{"turned a quarter", scene.Rotate(img)},
		{"flipped left to right", scene.Mirror(img)},
	} {
		a1, _ := goimagehash.AverageHash(img)
		a2, _ := goimagehash.AverageHash(v.img)
		d1, _ := goimagehash.DifferenceHash(img)
		d2, _ := goimagehash.DifferenceHash(v.img)
		p1, _ := goimagehash.PerceptionHash(img)
		p2, _ := goimagehash.PerceptionHash(v.img)
		x, _ := a1.Distance(a2)
		y, _ := d1.Distance(d2)
		z, _ := p1.Distance(p2)
		fmt.Printf("%-22s average %2d  difference %2d  perception %2d\n", v.name, x, y, z)
	}
}
