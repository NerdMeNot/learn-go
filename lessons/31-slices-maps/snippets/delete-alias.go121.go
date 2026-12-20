package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []int{1, 2, 3, 4, 5}
	t := slices.Delete(s, 1, 2)
	fmt.Println("t:", t, "len", len(t))
	fmt.Println("s:", s, "len", len(s)) // the same array, with the freed end zeroed
}
