// errgroup does not turn a panic into an error: a panicking function
// crashes the whole program. Wait may or may not get to print first.
package main

import (
	"fmt"

	"golang.org/x/sync/errgroup"
)

func parse(rows []string, i int) error {
	fmt.Println("row:", rows[i]) // i is out of range for the last call
	return nil
}

func main() {
	rows := []string{"a", "b"}
	var g errgroup.Group
	g.SetLimit(1) // one at a time, so the output is in order
	for i := range 3 {
		g.Go(func() error { return parse(rows, i) })
	}
	fmt.Println("Wait:", g.Wait())
}
