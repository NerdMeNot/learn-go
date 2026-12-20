package main

import "fmt"

var loaded int

func init() { loaded++ }

func main() {
	init() // run the set-up again, say for a test
	fmt.Println("loaded:", loaded)
}
