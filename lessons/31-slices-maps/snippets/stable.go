package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Order struct {
	ID     int
	Status string
}

func main() {
	// Orders arrive in ID order; sort them by status.
	var orders []Order
	statuses := []string{"paid", "new", "shipped", "new", "paid"}
	for id := 1; id <= 20; id++ {
		orders = append(orders, Order{id, statuses[id%len(statuses)]})
	}
	byStatus := func(a, b Order) int { return cmp.Compare(a.Status, b.Status) }

	unstable := slices.Clone(orders)
	slices.SortFunc(unstable, byStatus)
	stable := slices.Clone(orders)
	slices.SortStableFunc(stable, byStatus)

	fmt.Println("SortFunc, new orders:      ", ids(unstable, "new"))
	fmt.Println("SortStableFunc, new orders:", ids(stable, "new"))
}

func ids(orders []Order, status string) []int {
	var out []int
	for _, o := range orders {
		if o.Status == status {
			out = append(out, o.ID)
		}
	}
	return out
}
