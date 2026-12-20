// Names whose width on screen is not their number of code points.
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"unicode/utf8"
)

func main() {
	// 王小明 is 3 code points, each two columns wide on screen.
	// The last name is 4 code points: the dots are drawn on top of the e.
	names := []string{"Ada", "王小明", "Zoe\u0308"}

	// Debug draws a | where each column ends.
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', tabwriter.Debug)
	for _, name := range names {
		fmt.Fprintf(w, "%s\t%d code points\t\n", name, utf8.RuneCountInString(name))
	}
	w.Flush()
}
