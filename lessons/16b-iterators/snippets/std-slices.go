package main

import (
	"fmt"
	"slices"
)

func main() {
	langs := []string{"go", "rust", "c", "zig"}

	for i, s := range slices.All(langs) { // index and value, like range langs
		fmt.Print(i, "=", s, " ")
	}
	fmt.Println()

	for i, s := range slices.Backward(langs) { // last to first, with the index
		fmt.Print(i, "=", s, " ")
	}
	fmt.Println()

	for chunk := range slices.Chunk(langs, 3) { // sub-slices of up to 3
		fmt.Println("chunk:", chunk)
	}

	copied := slices.Collect(slices.Values(langs)) // a new slice from an iterator
	sorted := slices.Sorted(slices.Values(langs))  // the same, sorted
	more := slices.AppendSeq([]string{"odin"}, slices.Values(langs))
	fmt.Println("collected:", copied)
	fmt.Println("sorted:   ", sorted)
	fmt.Println("appended: ", more)
	fmt.Println("original: ", langs)
}
