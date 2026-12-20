package main

import (
	"fmt"
	"image"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func lit(m *image.Gray) int {
	n := 0
	for _, p := range m.Pix {
		if p > 127 {
			n++
		}
	}
	return n
}

func draw(s string, dot fixed.Point26_6) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, 60, 20))
	d := &font.Drawer{Dst: dst, Src: image.White, Face: basicfont.Face7x13, Dot: dot}
	d.DrawString(s)
	return dst
}

func main() {
	fmt.Println("lit pixels for \"Hi\" with the dot at...")
	fmt.Println("  (0, 0):  ", lit(draw("Hi", fixed.P(0, 0))))
	fmt.Println("  (0, 13): ", lit(draw("Hi", fixed.P(0, 13))))

	fmt.Println("\nan e, then two letters the font doesn't have:")
	for _, s := range []string{"e", "é", "日"} {
		m := draw(s, fixed.P(0, 13))
		fmt.Printf("  %q: %d lit pixels, no error\n", s, lit(m))
		for y := 3; y < 14; y++ {
			row := ""
			for x := 0; x < 8; x++ {
				if m.GrayAt(x, y).Y > 127 {
					row += "#"
				} else {
					row += "."
				}
			}
			fmt.Println("   ", row)
		}
	}
	_, ok := basicfont.Face7x13.GlyphAdvance('é')
	fmt.Println("\nFace.GlyphAdvance('é') ok:", ok)
}
