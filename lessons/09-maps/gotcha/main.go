package main

import "fmt"

type Inventory struct {
	counts map[string]int
}

func main() {
	var inv Inventory
	fmt.Println("apples:", inv.counts["apple"])
	inv.counts["apple"] = 3
	fmt.Println("apples:", inv.counts["apple"])
}
