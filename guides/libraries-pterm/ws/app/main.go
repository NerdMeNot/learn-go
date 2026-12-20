// Command ship asks two questions, then shows progress while it "ships".
package main

import (
	"fmt"
	"time"

	"github.com/pterm/pterm"
)

func main() {
	pterm.DefaultSection.Println("Ship a release")

	target, err := pterm.DefaultInteractiveSelect.
		WithOptions([]string{"staging", "production"}).
		WithFilter(false).
		Show("Where to?")
	if err != nil {
		pterm.Fatal.Println(err)
	}

	if target == "production" {
		ok, _ := pterm.DefaultInteractiveConfirm.Show("Really ship to production?")
		if !ok {
			pterm.Warning.Println("Cancelled. Nothing was shipped.")
			return
		}
	}

	spin, _ := pterm.DefaultSpinner.WithShowTimer(false).Start("Running the tests")
	time.Sleep(250 * time.Millisecond)
	spin.Success("Tests passed")

	steps := []string{"Build", "Upload", "Restart"}
	bar, _ := pterm.DefaultProgressbar.WithTotal(len(steps)).WithShowElapsedTime(false).Start("Shipping to " + target)
	for _, s := range steps {
		bar.UpdateTitle(s)
		pterm.Success.Println(s)
		time.Sleep(300 * time.Millisecond)
		bar.Increment()
	}
	bar.Stop()

	pterm.DefaultTable.WithHasHeader().WithData(pterm.TableData{
		{"Step", "Result"},
		{"Tests", "passed"},
		{"Deploy", fmt.Sprintf("%d steps to %s", len(steps), target)},
	}).Render()
	pterm.DefaultBox.WithTitle("Done").Println("Shipped to " + target)
}
