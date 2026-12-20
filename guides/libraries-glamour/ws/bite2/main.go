// Command bite2 renders a long line at width 20 and prints every output line
// quoted, so the padding Glamour adds is visible.
package main

import (
	"fmt"
	"strings"

	"charm.land/glamour/v2"
)

func main() {
	r, err := glamour.NewTermRenderer(glamour.WithStylePath("ascii"), glamour.WithWordWrap(24))
	if err != nil {
		panic(err)
	}
	out, err := r.Render("A short paragraph that has to wrap.")
	if err != nil {
		panic(err)
	}
	for i, line := range strings.Split(out, "\n") {
		fmt.Printf("%d %q\n", i, line)
	}
}
