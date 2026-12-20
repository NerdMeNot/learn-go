// The default alphabet starts with "_" and "-". How often does an ID start with one, and what
// happens when a command line meets an ID that starts with a hyphen?
package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

func main() {
	const n = 10000
	hyphen, underscore := 0, 0
	var first string
	for range n {
		id := gonanoid.Must()
		switch {
		case strings.HasPrefix(id, "-"):
			hyphen++
			if first == "" {
				first = id
			}
		case strings.HasPrefix(id, "_"):
			underscore++
		}
	}
	fmt.Printf("%d IDs: %d start with -, %d start with _ (one symbol in 64 would be about %d)\n",
		n, hyphen, underscore, n/64)

	// An ID is a fine thing to pass to a program, until it starts with "-".
	fs := flag.NewFlagSet("lookup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	err := fs.Parse([]string{first})
	fmt.Println("\nlookup", first)
	fmt.Println("  error:", err)
	fmt.Println("  positional arguments:", fs.Args())
}
