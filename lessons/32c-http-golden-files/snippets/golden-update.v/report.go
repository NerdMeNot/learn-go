package report

import (
	"fmt"
	"io"
)

// Day is one line of the forecast.
type Day struct {
	Name      string
	Low, High int
}

// Render writes the forecast as a table.
func Render(w io.Writer, days []Day) {
	fmt.Fprintf(w, "%-4s %5s %5s\n", "DAY", "LOW", "HIGH")
	for _, d := range days {
		fmt.Fprintf(w, "%-4s %5d %5d\n", d.Name, d.Low, d.High)
	}
}
