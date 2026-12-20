package main

import "fmt"

type Counter struct {
	n int
}

// Returning the address of a local is fine in Go: the compiler sees that c
// outlives the call and puts it on the heap.
func NewCounter(start int) *Counter {
	c := Counter{n: start}
	return &c
}

var all []*Counter

func main() {
	for i := range 3 {
		all = append(all, NewCounter(40+i))
	}
	for _, c := range all {
		fmt.Println("n =", c.n)
	}
}
