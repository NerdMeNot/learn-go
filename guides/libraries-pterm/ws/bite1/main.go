// Command bite1 starts a spinner two ways and stops it the same way both times.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/pterm/pterm"
)

func main() {
	base := pterm.DefaultSpinner.WithShowTimer(false).WithText("Working")

	switch os.Args[1] {
	case "wrong":
		base.Start() // the running spinner is the return value, and it is thrown away
		time.Sleep(250 * time.Millisecond)
		base.Stop()
	case "right":
		spin, _ := base.Start()
		time.Sleep(250 * time.Millisecond)
		spin.Stop()
	}

	fmt.Println("Stop was called.")
	time.Sleep(250 * time.Millisecond)
	fmt.Println("Exiting.")
}
