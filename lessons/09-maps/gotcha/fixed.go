package main

import "fmt"

type Inventory struct {
	counts map[string]int
}

// NewInventory makes the map, so every Inventory starts ready to write to.
func NewInventory() *Inventory {
	return &Inventory{counts: map[string]int{}}
}

func main() {
	inv := NewInventory()
	fmt.Println("apples:", inv.counts["apple"])
	inv.counts["apple"] = 3
	fmt.Println("apples:", inv.counts["apple"])
}
