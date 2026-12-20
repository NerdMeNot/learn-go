package main

import (
	"fmt"
	"os"
)

func run() int {
	fmt.Println("tests ran")
	return 0
}

// The deferred call runs when testMain returns; os.Exit comes after, in its caller.
// In a real TestMain (Go 1.15 and later), return without os.Exit and go test uses m.Run's code.
func testMain() int {
	fmt.Println("setup")
	defer fmt.Println("teardown")
	return run()
}

func main() {
	os.Exit(testMain())
}
