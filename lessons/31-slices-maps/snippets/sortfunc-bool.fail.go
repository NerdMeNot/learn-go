package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"di", "bo", "ana"}
	// "Is a before b?" Yes or no.
	slices.SortFunc(names, func(a, b string) bool { return a < b })
	fmt.Println(names)
}
