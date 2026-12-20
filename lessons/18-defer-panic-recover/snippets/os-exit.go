package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("deferred: flush the log") // never printed
	fmt.Println("about to exit")
	os.Exit(0) // log.Fatal and os.Exit(1) skip deferred calls the same way
}
