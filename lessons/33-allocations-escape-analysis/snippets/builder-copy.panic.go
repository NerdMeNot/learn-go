package main

import (
	"fmt"
	"strings"
)

// A Line wraps a Builder: the struct holds the Builder itself, not a pointer.
type Line struct{ b strings.Builder }

func main() {
	var first Line
	first.b.WriteString("hello")
	second := first // copies the Builder, and the pointer to its bytes
	second.b.WriteString(", world")
	fmt.Println(second.b.String())
}
