// How much room Fiber's path buffer has after "/borrow/alice": it grows with slices.Grow.
package main

import (
	"fmt"
	"slices"
)

func main() {
	for _, path := range []string{"/borrow/alice", "/search/pasta", "/search/frankenstein"} {
		fmt.Printf("%-21s %d bytes\n", path, len(path))
	}
	buf := slices.Grow([]byte(nil), len("/borrow/alice"))
	fmt.Println("a new buffer for /borrow/alice has room for", cap(buf))
}
