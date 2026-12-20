package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers"
)

// square draws a black 10 mm square at (0, 0) on a canvas 100 mm wide and 60 mm high.
func square(system canvas.CoordSystem) *canvas.Canvas {
	c := canvas.New(100, 60)
	ctx := canvas.NewContext(c)
	ctx.SetCoordSystem(system)
	ctx.SetFillColor(canvas.Black)
	ctx.DrawPath(0, 0, canvas.Rectangle(10, 10))
	return c
}

func render(c *canvas.Canvas, opts ...any) image.Image {
	var buf bytes.Buffer
	if err := c.Write(&buf, renderers.PNG(opts...)); err != nil {
		panic(err)
	}
	img, _, err := image.Decode(&buf)
	if err != nil {
		panic(err)
	}
	return img
}

func isBlack(c color.Color) bool {
	r, g, b, a := c.RGBA()
	return a > 0 && r == 0 && g == 0 && b == 0
}

func main() {
	c := square(canvas.CartesianI)
	for _, res := range []struct {
		name string
		opts []any
	}{
		{"default", nil},
		{"DPMM(4)", []any{canvas.DPMM(4)}},
		{"DPI(300)", []any{canvas.DPI(300)}},
	} {
		b := render(c, res.opts...).Bounds()
		fmt.Printf("%-8s %4d x %-4d pixels\n", res.name, b.Dx(), b.Dy())
	}

	fmt.Println()
	for _, system := range []struct {
		name   string
		system canvas.CoordSystem
	}{
		{"CartesianI (the default)", canvas.CartesianI},
		{"CartesianIV", canvas.CartesianIV},
	} {
		img := render(square(system.system))
		fmt.Printf("%-25s black in the top-left corner: %-5v  in the bottom-left corner: %v\n",
			system.name, isBlack(img.At(2, 2)), isBlack(img.At(2, 57)))
	}
}
