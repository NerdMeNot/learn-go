package main

import (
	"fmt"
	"slices"
)

func main() {
	sorted := []int{3, 7, 19, 42}
	i, found := slices.BinarySearch(sorted, 19)
	fmt.Println("19:", i, found)
	i, found = slices.BinarySearch(sorted, 20)
	fmt.Println("20:", i, found, "(where it would go)")
	sorted = slices.Insert(sorted, i, 20) // keeps the slice sorted
	fmt.Println(sorted)

	unsorted := []int{42, 3, 19, 7}
	i, found = slices.BinarySearch(unsorted, 42)
	fmt.Println("42 in an unsorted slice:", i, found) // no error: just a wrong answer
}
