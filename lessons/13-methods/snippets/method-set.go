package main

import "fmt"

type Adder interface{ Add(price int) }

type Cart struct{ total int }

func (c *Cart) Add(price int) { c.total += price }

func addBag(a Adder) { a.Add(1) }

func main() {
	var cart Cart
	addBag(&cart) // *Cart has Add; Cart does not
	addBag(&cart)
	fmt.Println("total:", cart.total)
}
