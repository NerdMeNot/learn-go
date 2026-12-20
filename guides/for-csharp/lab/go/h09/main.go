package main

import "fmt"

func main() {
	// Reading a missing key gives the zero value, with no error.
	ages := map[string]int{"ana": 31}
	fmt.Println("bo:", ages["bo"])

	// A map that was declared but never made is nil. Reading it works; writing panics.
	var counts map[string]int
	fmt.Println("len:", len(counts))
	counts["x"] = 1
}
