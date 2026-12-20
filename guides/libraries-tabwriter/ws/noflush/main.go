// Three lines written to a tabwriter that is never flushed.
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

func main() {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "YOUR TASKS")
	fmt.Fprintln(w, "1\twrite the report")
	fmt.Fprintln(w, "2\treview the budget")

	fmt.Println("(end of program)")
}
