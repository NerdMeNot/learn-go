package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2}
	clear(m) // deletes every entry
	fmt.Println("map:", m, "len", len(m))

	s := []int{1, 2, 3}
	clear(s) // sets every element to its zero value; the length stays
	fmt.Println("slice:", s, "len", len(s))

	s = s[:0] // to empty a slice and keep its array, reslice it
	fmt.Println("resliced:", s, "len", len(s), "cap", cap(s))
}
