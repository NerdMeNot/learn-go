// Command dumb asks one question twice, wiring the accessible switch two ways.
// Run it with TERM=dumb and no terminal attached.
package main

import (
	"fmt"
	"os"

	"charm.land/huh/v2"
)

func main() {
	var name string
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Name?").Value(&name),
	))

	switch os.Args[1] {
	case "readme":
		// The snippet from the README.
		form.WithAccessible(os.Getenv("ACCESSIBLE") != "")
	case "guarded":
		// Only ever turn it on.
		if os.Getenv("ACCESSIBLE") != "" {
			form.WithAccessible(true)
		}
	}

	err := form.Run()
	fmt.Printf("err = %v, name = %q\n", err, name)
}
