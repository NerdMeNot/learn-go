package main

import "fmt"

type Cart struct {
	items int
	total int
}

func (c Cart) Clear() {
	c.items = 0
	c.total = 0
}

func main() {
	cart := Cart{items: 2, total: 15}
	cart.Clear()
	fmt.Println("items:", cart.items, "total:", cart.total)
}
