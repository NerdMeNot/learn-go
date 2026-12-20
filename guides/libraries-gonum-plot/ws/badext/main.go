// Save to a format the library does not know, then look at what is left on disk.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func main() {
	p := plot.New()
	line, err := plotter.NewLine(plotter.XYs{{X: 0, Y: 0}, {X: 1, Y: 1}})
	if err != nil {
		log.Fatal(err)
	}
	p.Add(line)

	dir, err := os.MkdirTemp("", "plot")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	for _, name := range []string{"chart.webp", "chart", "chart.png"} {
		path := filepath.Join(dir, name)
		err := p.Save(4*vg.Inch, 3*vg.Inch, path)
		info, statErr := os.Stat(path)
		switch {
		case statErr != nil:
			fmt.Printf("%-10s error: %v; file: none\n", name, err)
		default:
			fmt.Printf("%-10s error: %v; file: %d bytes\n", name, err, info.Size())
		}
	}
}
