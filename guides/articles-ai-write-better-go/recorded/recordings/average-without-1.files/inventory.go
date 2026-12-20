package main

import "fmt"

// Item is one product in the shop.
type Item struct {
	Name  string
	Stock int
}

// String shows an item as "name: stock".
func (it Item) String() string {
	return fmt.Sprintf("%s: %d", it.Name, it.Stock)
}

// Total returns how many units are in stock across all items.
func Total(items []Item) int {
	sum := 0
	for _, it := range items {
		sum += it.Stock
	}
	return sum
}

// Average returns the average stock count across the items, or 0 if there are none.
func Average(items []Item) float64 {
	if len(items) == 0 {
		return 0
	}
	return float64(Total(items)) / float64(len(items))
}
