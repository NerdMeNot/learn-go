package main

import (
	"bufio"
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Words reads words from a reader. It returns a single-use iterator:
// the reader is consumed, and there is no way back to its start.
func Words(sc *bufio.Scanner) iter.Seq[string] {
	return func(yield func(string) bool) {
		for sc.Scan() {
			if !yield(sc.Text()) {
				return
			}
		}
	}
}

func main() {
	sc := bufio.NewScanner(strings.NewReader("one two three four"))
	sc.Split(bufio.ScanWords)
	words := Words(sc)

	for w := range words {
		fmt.Println("first loop:", w)
		if w == "two" {
			break
		}
	}
	fmt.Println("second loop:", slices.Collect(words)) // carries on from the reader
	fmt.Println("third loop: ", slices.Collect(words)) // nothing left

	nums := slices.Values([]int{1, 2, 3}) // over a slice: walks it again every time
	fmt.Println("reusable:", slices.Collect(nums), slices.Collect(nums))
}
