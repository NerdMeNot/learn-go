package main

import (
	"fmt"
	"iter"
	"slices"
)

func main() {
	next, stop := iter.Pull(slices.Values([]string{"a", "b", "c"}))
	defer stop()

	v, ok := next()
	fmt.Println("first: ", v, ok)
	v, ok = next()
	fmt.Println("second:", v, ok)

	stop() // done early: let the iterator finish
	v, ok = next()
	fmt.Printf("after stop: %q %v\n", v, ok)
	// The deferred stop() runs again at the end; a second stop does nothing.

	// Pull2 does the same for a Seq2: next returns both values and ok.
	next2, stop2 := iter.Pull2(slices.All([]string{"x", "y"}))
	defer stop2()
	for {
		i, s, ok := next2()
		if !ok {
			break
		}
		fmt.Println("pair:", i, s)
	}
}
