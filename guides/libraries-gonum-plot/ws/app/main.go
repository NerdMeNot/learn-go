// Draw sign-ups per week as a line with dots, then save the same plot as PNG, SVG and PDF.
package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"os"
	"path/filepath"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func main() {
	signups := plotter.XYs{
		{X: 1, Y: 12}, {X: 2, Y: 18}, {X: 3, Y: 25}, {X: 4, Y: 31},
		{X: 5, Y: 29}, {X: 6, Y: 44}, {X: 7, Y: 52}, {X: 8, Y: 61},
	}

	p := plot.New()
	p.Title.Text = "Sign-ups per week"
	p.X.Label.Text = "week"
	p.Y.Label.Text = "sign-ups"

	line, err := plotter.NewLine(signups)
	if err != nil {
		log.Fatal(err)
	}
	dots, err := plotter.NewScatter(signups)
	if err != nil {
		log.Fatal(err)
	}
	p.Add(line, dots)
	p.Legend.Add("sign-ups", line, dots)

	dir, err := os.MkdirTemp("", "plot")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	for _, name := range []string{"signups.png", "signups.svg", "signups.pdf"} {
		path := filepath.Join(dir, name)
		if err := p.Save(6*vg.Inch, 4*vg.Inch, path); err != nil {
			log.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-12s %6d bytes", name, len(data))
		switch filepath.Ext(name) {
		case ".png":
			cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf(", %d x %d pixels\n", cfg.Width, cfg.Height)
		case ".svg":
			fmt.Printf(", title is text in the file: %t\n", bytes.Contains(data, []byte("Sign-ups per week")))
		case ".pdf":
			fmt.Printf(", starts with %q\n", data[:5])
		}
	}
}
