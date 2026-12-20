package main

import (
	"fmt"
	"slices"
)

func main() {
	var hours []int // nobody has logged any yet
	fmt.Println("most hours:", slices.Max(hours))
}
