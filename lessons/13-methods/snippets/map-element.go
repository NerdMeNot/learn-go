package main

import "fmt"

type Cart struct{ items int }

func (c *Cart) Add() { c.items++ }

func main() {
	// Copy out, change, store back.
	carts := map[string]Cart{"ana": {}}
	c := carts["ana"]
	c.Add()
	carts["ana"] = c
	fmt.Println("ana:", carts["ana"].items)

	// Or keep pointers in the map.
	shared := map[string]*Cart{"bo": {}}
	shared["bo"].Add()
	fmt.Println("bo:", shared["bo"].items)

	// Slice elements do have addresses.
	list := []Cart{{}, {}}
	list[0].Add()
	fmt.Println("list[0]:", list[0].items)
}
