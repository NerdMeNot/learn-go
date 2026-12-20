// Command tasks prints the task list as an aligned table. The status is in
// colour when standard output is a terminal and NO_COLOR is not set.
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

// colour reports whether to write colour escape codes to standard output.
func colour() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

var codes = map[string]string{"done": "\x1b[32m", "late": "\x1b[31m"}

func main() {
	on := colour()
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPRI\tTITLE\tSTATUS")
	for _, t := range tasks {
		status := t.Status
		if code, ok := codes[status]; ok && on {
			status = code + status + "\x1b[0m"
		}
		// The status is the last cell of the line, so it is not part of an
		// aligned column and its escape codes cannot throw the padding off.
		fmt.Fprintf(w, "%d\t%d\t%s\t%s\n", t.ID, t.Priority, t.Title, status)
	}
	w.Flush()
}
