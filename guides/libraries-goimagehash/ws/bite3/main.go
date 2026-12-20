// ExtAverageHash with sizes other than 8x8 and 16x16. Two pictures that differ
// only in the top right are hashed at 8x8, at 16x4 and at 4x16.
package main

import (
	"fmt"
	"image"
	"image/color"

	"example.com/imghash/scene"
	"github.com/corona10/goimagehash"
)

func main() {
	a := scene.Render(scene.Harbour, 800, 800)
	b := image.NewRGBA(a.Bounds())
	copy(b.Pix, a.Pix)
	for y := 0; y < 400; y++ {
		for x := 400; x < 800; x++ {
			b.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}

	for _, size := range [][2]int{{8, 8}, {16, 4}} {
		ha, err := goimagehash.ExtAverageHash(a, size[0], size[1])
		if err != nil {
			fmt.Println(err)
			return
		}
		hb, _ := goimagehash.ExtAverageHash(b, size[0], size[1])
		dist, _ := ha.Distance(hb)
		fmt.Printf("%2dx%-2d bits %d  distance %2d\n", size[0], size[1], ha.Bits(), dist)
	}

	fmt.Println("now 4x16:")
	goimagehash.ExtAverageHash(a, 4, 16)
}
