package main

import (
	"fmt"
	"image"
	_ "image/png"
	"os"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers"
	"golang.org/x/image/font/gofont/goregular"
)

func main() {
	fonts := canvas.NewFontFamily("go")
	fonts.MustLoadFont(goregular.TTF, 0, canvas.FontRegular)
	label := fonts.Face(10, canvas.Black)

	// A canvas is a sheet of paper, 100 mm wide and 60 mm high.
	c := canvas.New(100, 60)
	ctx := canvas.NewContext(c)

	ctx.SetFillColor(canvas.White)
	ctx.DrawPath(0, 0, canvas.Rectangle(100, 60))

	days := []string{"Mon", "Tue", "Wed"}
	sales := []float64{12, 30, 21}
	ctx.SetFillColor(canvas.Hex("#2a6fdb"))
	for i, v := range sales {
		x := 15 + float64(i)*25
		ctx.DrawPath(x, 10, canvas.Rectangle(15, v))
		ctx.DrawText(x+7.5, 3, canvas.NewTextLine(label, days[i], canvas.Center))
	}

	// The same drawing, three ways. The file extension picks the renderer.
	for _, name := range []string{"chart.svg", "chart.pdf", "chart.png"} {
		if err := renderers.Write(name, c); err != nil {
			panic(err)
		}
		info, err := os.Stat(name)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-10s %7d bytes\n", name, info.Size())
	}

	svg, _ := os.ReadFile("chart.svg")
	fmt.Printf("\nthe SVG starts: %s...\n", svg[:130])

	pdf, _ := os.ReadFile("chart.pdf")
	fmt.Printf("the PDF starts: %q\n", pdf[:8])

	f, _ := os.Open("chart.png")
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		panic(err)
	}
	fmt.Printf("the PNG is %d x %d pixels\n", cfg.Width, cfg.Height)
}
