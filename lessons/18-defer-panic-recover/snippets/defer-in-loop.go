package main

import "fmt"

// conn stands in for a file or a network connection, and counts how many are open.
type conn struct{ name string }

var open, maxOpen int

func dial(name string) *conn {
	open++
	maxOpen = max(maxOpen, open)
	return &conn{name}
}

func (c *conn) Close() { open-- }

// copyAll defers inside the loop: nothing is closed until copyAll returns.
func copyAll(names []string) {
	for _, n := range names {
		c := dial(n)
		defer c.Close()
	}
}

// copyOne gives each connection its own function, so defer closes it every time round.
func copyOne(name string) {
	c := dial(name)
	defer c.Close()
}

func main() {
	names := []string{"a", "b", "c", "d", "e"}

	copyAll(names)
	fmt.Println("defer in the loop, open at once:", maxOpen)

	maxOpen = 0
	for _, n := range names {
		copyOne(n)
	}
	fmt.Println("a function per item, open at once:", maxOpen)
}
