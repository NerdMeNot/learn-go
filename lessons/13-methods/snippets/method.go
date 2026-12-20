package main

import "fmt"

type Cart struct {
	items int
	total int
}

func (c Cart) Summary() string {
	return fmt.Sprintf("%d items, total %d", c.items, c.total)
}

func main() {
	cart := Cart{items: 2, total: 15}
	fmt.Println(cart.Summary())
}
