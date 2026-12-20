package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"di", "bo", "Zoe", "ana"}
	slices.Sort(names)
	fmt.Println(names)
}
