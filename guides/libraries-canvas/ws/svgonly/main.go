package main

import (
	"os"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/svg"
)

func main() {
	c := canvas.New(30, 20)
	ctx := canvas.NewContext(c)
	ctx.SetFillColor(canvas.Hex("#2a6fdb"))
	ctx.DrawPath(5, 5, canvas.RoundedRectangle(20, 10, 3))

	// Same drawing as before, but this time talking to the SVG renderer directly.
	r := svg.New(os.Stdout, 30, 20, nil)
	c.RenderTo(r)
	if err := r.Close(); err != nil {
		panic(err)
	}
}
