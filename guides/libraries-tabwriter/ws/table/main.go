// The same rows with plain tabs, then through a tabwriter.
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

func main() {
	rows := []string{
		"NAME\tCITY\tOPEN TASKS",
		"Ada\tLondon\t3",
		"Bartholomew\tRio de Janeiro\t12",
		"Cy\tOslo\t1",
	}

	fmt.Println("Plain tabs:")
	for _, row := range rows {
		fmt.Println(row)
	}

	fmt.Println("\nThrough a tabwriter:")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, row := range rows {
		fmt.Fprintln(w, row)
	}
	// A line with no tab in it ends the table. The next one is sized afresh.
	fmt.Fprintln(w)
	fmt.Fprintln(w, "ID\tDONE")
	fmt.Fprintln(w, "7\tyes")
	w.Flush()
}
