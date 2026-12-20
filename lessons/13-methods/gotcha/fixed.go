package main

import "fmt"

type Cart struct {
	items int
	total int
}

// A pointer receiver: Add changes the caller's Cart, not a copy.
func (c *Cart) Add(price int) {
	c.items++
	c.total += price
}

func main() {
	var cart Cart
	cart.Add(12)
	cart.Add(3)
	fmt.Println("items:", cart.items, "total:", cart.total)
}
