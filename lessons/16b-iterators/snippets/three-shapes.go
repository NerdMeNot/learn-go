package main

import (
	"fmt"
	"iter"
)

// No values: the loop body runs once per call of yield.
func threeTimes(yield func() bool) {
	for range 3 {
		if !yield() {
			return
		}
	}
}

// One value per step.
func evens(yield func(int) bool) {
	for n := 0; n <= 6; n += 2 {
		if !yield(n) {
			return
		}
	}
}

// Two values per step.
func letters(yield func(int, string) bool) {
	for i, s := range []string{"a", "b"} {
		if !yield(i, s) {
			return
		}
	}
}

func main() {
	for range threeTimes {
		fmt.Print("tick ")
	}
	fmt.Println()

	for n := range evens {
		fmt.Print(n, " ")
	}
	fmt.Println()

	for i, s := range letters {
		fmt.Println(i, s)
	}

	// iter.Seq is only a name for that function type.
	var s iter.Seq[int] = evens
	var s2 iter.Seq2[int, string] = letters
	fmt.Printf("%T\n%T\n", s, s2)
}
