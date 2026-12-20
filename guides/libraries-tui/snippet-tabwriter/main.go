// The same table with the status moved into the middle, coloured, and the IDs
// right-aligned with tabwriter.AlignRight.
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

var codes = map[string]string{"done": "\x1b[32m", "late": "\x1b[31m"}

func main() {
	fmt.Println("AlignRight, Debug shows the cells:")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(w, "ID\tTITLE\tPRI")
	for _, t := range tasks {
		fmt.Fprintf(w, "%d\t%s\t%d\n", t.ID, t.Title, t.Priority)
	}
	w.Flush()

	fmt.Println("\nThe same with a tab after the last cell:")
	w = tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(w, "ID\tTITLE\tPRI\t")
	for _, t := range tasks {
		fmt.Fprintf(w, "%d\t%s\t%d\t\n", t.ID, t.Title, t.Priority)
	}
	w.Flush()

	fmt.Println("\nA coloured column:")
	w = tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATUS\tTITLE")
	for _, t := range tasks {
		status := t.Status
		if code, ok := codes[status]; ok {
			status = code + status + "\x1b[0m"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\n", t.ID, status, t.Title)
	}
	w.Flush()
}
