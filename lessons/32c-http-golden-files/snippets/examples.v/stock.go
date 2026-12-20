// Package stock keeps counts of items in a shop.
package stock

import (
	"fmt"
	"slices"
)

// Stock maps an item to how many are in the shop.
type Stock map[string]int

// Add puts n more of item in stock.
func (s Stock) Add(item string, n int) { s[item] += n }

// Low returns the items with fewer than limit in stock, sorted.
func (s Stock) Low(limit int) []string {
	var low []string
	for item, n := range s {
		if n < limit {
			low = append(low, item)
		}
	}
	slices.Sort(low)
	return low
}

// Print writes one line per item, in no particular order.
func (s Stock) Print() {
	for item, n := range s {
		fmt.Printf("%s: %d\n", item, n)
	}
}
