package main

import "fmt"

func main() {
	composed := "é"    // é as one code point
	decomposed := "é" // e followed by a combining accent
	fmt.Println(composed, decomposed)
	fmt.Println("equal:", composed == decomposed)
	fmt.Println("len:", len(composed), len(decomposed))
}
