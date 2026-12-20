// A log axis and a data point of zero: where does it go wrong?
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
	// Requests per hour. Nobody is awake at 3am.
	requests := plotter.XYs{{X: 1, Y: 120}, {X: 2, Y: 45}, {X: 3, Y: 0}, {X: 4, Y: 900}}

	p := plot.New()
	p.Y.Scale = plot.LogScale{}
	p.Y.Tick.Marker = plot.LogTicks{}

	line, err := plotter.NewLine(requests)
	if err != nil {
		log.Fatal(err)
	}
	p.Add(line)
	fmt.Println("line added, no error")

	dir, err := os.MkdirTemp("", "plot")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	fmt.Println("saving...")
	if err := p.Save(4*vg.Inch, 3*vg.Inch, filepath.Join(dir, "requests.png")); err != nil {
		log.Fatal(err)
	}
	fmt.Println("saved")
}
