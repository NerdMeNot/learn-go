// Command tasks prints the task list with fatih/color: the status in colour,
// and a warning on standard error for each late task.
package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/fatih/color"
)

// Made when the package is initialised, before main parses the flags.
var (
	green = color.New(color.FgGreen)
	red   = color.New(color.FgRed, color.Bold)
)

func main() {
	force := flag.Bool("color", false, "colour even when the output is not a terminal")
	flag.Parse()
	if *force {
		color.NoColor = false // the README's advice for CI logs
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPRI\tTITLE\tSTATUS")
	for _, t := range tasks {
		status := t.Status
		switch status {
		case "done":
			status = green.Sprint(status)
		case "late":
			status = red.Sprint(status)
		}
		fmt.Fprintf(w, "%d\t%d\t%s\t%s\n", t.ID, t.Priority, t.Title, status)
	}
	w.Flush()

	for _, t := range tasks {
		if t.Status == "late" {
			red.Fprintf(os.Stderr, "warning: task %d is late\n", t.ID)
		}
	}
}
