// Command bite3 asks for a project name, and gives up waiting after two seconds.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/pterm/pterm"
	"golang.org/x/term"
)

func main() {
	check := flag.Bool("check", false, "stop early when stdin is not a terminal")
	flag.Parse()

	if *check && !term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Println("stdin is not a terminal, so there is nobody to ask. Pass the name as a flag instead.")
		os.Exit(2)
	}

	answer := make(chan string)
	go func() {
		name, _ := pterm.DefaultInteractiveTextInput.Show("Project name")
		answer <- name
	}()

	select {
	case name := <-answer:
		fmt.Println("Got", name)
	case <-time.After(2 * time.Second):
		fmt.Println("No answer after 2 seconds.")
	}
}
