// Command bite2 prints a spinner and two status lines, on a terminal or into a log.
package main

import (
	"flag"
	"os"
	"time"

	"github.com/pterm/pterm"
	"golang.org/x/term"
)

func main() {
	// The flag is only here so one program can be run both ways.
	guard := flag.Bool("guard", false, "turn styling off when stdout is not a terminal")
	flag.Parse()

	if *guard && !term.IsTerminal(int(os.Stdout.Fd())) {
		pterm.DisableStyling()
	}

	spin, _ := pterm.DefaultSpinner.WithShowTimer(false).Start("Building")
	time.Sleep(250 * time.Millisecond)
	spin.Success("Built")

	pterm.Info.Println("2 packages changed")
}
