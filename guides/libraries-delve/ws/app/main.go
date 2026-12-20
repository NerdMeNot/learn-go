package main

import "fmt"

type order struct {
	id    int
	items []string
	total float64
}

func price(item string) float64 {
	if item == "tea" {
		return 2.5
	}
	return 4
}

func summarise(o order) float64 {
	sum := 0.0
	for _, it := range o.items {
		sum += price(it)
	}
	return sum
}

func main() {
	o := order{id: 7, items: []string{"tea", "cake", "tea"}}
	o.total = summarise(o)
	fmt.Println("order", o.id, "costs", o.total)
}
