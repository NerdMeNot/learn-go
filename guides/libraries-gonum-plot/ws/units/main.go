// Ask Save for three sizes and read back how many pixels each PNG has.
package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"log"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/vgimg"
)

// px converts pixels to the points Save wants, at the default 96 dots per inch.
func px(n int) vg.Length {
	return vg.Length(n) * vg.Inch / vgimg.DefaultDPI
}

func main() {
	p := plot.New()
	line, err := plotter.NewLine(plotter.XYs{{X: 0, Y: 0}, {X: 1, Y: 1}})
	if err != nil {
		log.Fatal(err)
	}
	p.Add(line)

	sizes := []struct {
		asked string
		w, h  vg.Length
	}{
		{"Save(400, 300)", 400, 300},
		{"Save(4*vg.Inch, 3*vg.Inch)", 4 * vg.Inch, 3 * vg.Inch},
		{"Save(px(800), px(600))", px(800), px(600)},
	}
	for _, s := range sizes {
		wt, err := p.WriterTo(s.w, s.h, "png")
		if err != nil {
			log.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := wt.WriteTo(&buf); err != nil {
			log.Fatal(err)
		}
		cfg, _, err := image.DecodeConfig(&buf)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-28s -> %d x %d pixels\n", s.asked, cfg.Width, cfg.Height)
	}
}
