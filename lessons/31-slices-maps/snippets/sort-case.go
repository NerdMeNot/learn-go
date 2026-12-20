package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	names := []string{"di", "bo", "Zoe", "ana"}

	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	fmt.Println(names)
}
