// Errors for what comes from outside; panic for bugs in the program itself.
package main

import (
	"fmt"
	"os"
	"regexp"
)

func main() {
	// A pattern the user typed: a bad one is their mistake, so Compile returns an error.
	if _, err := regexp.Compile(os.Args[1]); err != nil {
		fmt.Println("bad pattern from the user:", err)
	}

	// A pattern written in the source: a bad one is a bug, so MustCompile panics.
	digits := regexp.MustCompile(`[0-9]+(`)
	fmt.Println(digits.MatchString("42"))
}
