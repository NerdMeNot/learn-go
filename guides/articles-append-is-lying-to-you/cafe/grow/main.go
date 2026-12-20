// Appends a million numbers, one at a time, and counts how often append had to move house.
package main

import "fmt"

func main() {
	var s []int
	moves, copied := 0, 0
	for i := range 1_000_000 {
		if len(s) == cap(s) && len(s) > 0 {
			moves++
			copied += len(s)
		}
		s = append(s, i)
	}
	fmt.Printf("appends:              %13d\n", len(s))
	fmt.Printf("times it moved:       %13d\n", moves)
	fmt.Printf("numbers copied:       %13d\n", copied)

	always := 0 // if every append made a fresh copy of what was already there
	for i := range 1_000_000 {
		always += i
	}
	fmt.Printf("copied if it always moved: %d\n", always)
}
