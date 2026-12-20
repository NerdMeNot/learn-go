package main

import (
	"fmt"
	"strings"
)

func main() {
	width := 3 - len("hello") // a bug: the text is wider than the column
	fmt.Println("padding with", width)
	fmt.Println("hello" + strings.Repeat(" ", width) + "|")
}
