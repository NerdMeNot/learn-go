package main

import "fmt"

type Cart struct{ items int }

func (c *Cart) Add() { c.items++ }

func main() {
	carts := map[string]Cart{"ana": {}}
	carts["ana"].Add()
	fmt.Println(carts)
}
