// Command app asks three questions, then shows a spinner while it "bakes".
// Set ACCESSIBLE=1 for plain line-by-line prompts instead of the full-screen form.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"charm.land/huh/v2"
	"charm.land/huh/v2/spinner"
)

func main() {
	accessible := os.Getenv("ACCESSIBLE") != ""

	var name, size string
	var cookie bool

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Name for the order?").
				Value(&name).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errors.New("we need a name")
					}
					return nil
				}),
			huh.NewSelect[string]().
				Title("Size?").
				Options(huh.NewOptions("small", "medium", "large")...).
				Value(&size),
			huh.NewConfirm().
				Title("Add a cookie?").
				Value(&cookie),
		),
	).WithAccessible(accessible)

	if err := form.Run(); err != nil {
		log.Fatal(err)
	}

	err := spinner.New().
		Title("Baking...").
		WithAccessible(accessible).
		Action(func() { time.Sleep(time.Second) }).
		Run()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n%s, one %s coffee, cookie: %t\n", name, size, cookie)
}
