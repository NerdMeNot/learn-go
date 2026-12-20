// Set the Y axis range before p.Add and after it, and print what the axis ended up with.
package main

import (
	"fmt"
	"log"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
)

func main() {
	// Response times between 80 and 120 milliseconds.
	times := plotter.XYs{{X: 1, Y: 95}, {X: 2, Y: 80}, {X: 3, Y: 120}, {X: 4, Y: 100}}
	line, err := plotter.NewLine(times)
	if err != nil {
		log.Fatal(err)
	}

	a := plot.New()
	a.Y.Min = 0 // before Add
	a.Add(line)
	fmt.Printf("Y.Min = 0 before Add:                 axis runs %v to %v\n", a.Y.Min, a.Y.Max)

	b := plot.New()
	b.Y.Min, b.Y.Max = 90, 110 // before Add
	b.Add(line)
	fmt.Printf("Y.Min, Y.Max = 90, 110 before Add:    axis runs %v to %v\n", b.Y.Min, b.Y.Max)

	c := plot.New()
	c.Add(line)
	c.Y.Min, c.Y.Max = 90, 110 // after Add
	fmt.Printf("Y.Min, Y.Max = 90, 110 after Add:     axis runs %v to %v\n", c.Y.Min, c.Y.Max)
}
