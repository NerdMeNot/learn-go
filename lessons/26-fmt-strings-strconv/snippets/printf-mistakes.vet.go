package main

import (
	"errors"
	"fmt"
	"os"
)

// logf passes its format and arguments on to Printf, so vet checks its calls too.
func logf(format string, args ...any) {
	fmt.Fprint(os.Stdout, "log: ")
	fmt.Printf(format, args...)
}

func main() {
	name, n := "ana", 3
	err := errors.New("disk full")

	fmt.Printf("%d items for %s\n", name, n) // arguments swapped
	fmt.Printf("%s has %d items\n", name)    // an argument missing
	fmt.Printf("%s\n", name, n)              // one argument too many
	fmt.Println("items: %d", n)              // a verb in Println
	fmt.Printf("failed: %w\n", err)          // %w outside Errorf
	logf("%d users\n", name)                 // a wrapper of your own
}
