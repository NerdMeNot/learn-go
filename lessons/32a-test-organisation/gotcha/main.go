package main

import (
	"fmt"
	"os"
)

// run stands in for m.Run: it runs the tests and returns the exit code.
func run() int {
	fmt.Println("tests ran")
	return 0
}

// The shape of a common TestMain: set up, defer the teardown, exit with the tests' code.
func main() {
	fmt.Println("setup")
	defer fmt.Println("teardown")
	os.Exit(run())
}
