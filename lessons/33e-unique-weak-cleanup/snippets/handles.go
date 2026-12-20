package main

import (
	"fmt"
	"strings"
	"unique"
)

func main() {
	a := unique.Make("Germany")
	b := unique.Make(strings.Clone("Germany")) // a separate copy, same text
	c := unique.Make("Netherlands")

	fmt.Println("a == b:", a == b)
	fmt.Println("a == c:", a == c)
	fmt.Println("a.Value():", a.Value())
}
