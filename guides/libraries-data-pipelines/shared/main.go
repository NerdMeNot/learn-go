package main

import (
	"context"
	"fmt"
	"runtime"
	"strings"
)

// main is the same in every version. Each version's pipeline.go supplies the three
// functions it calls: revenue, largest and customers.
func main() {
	fmt.Println("revenue by country, paid orders, largest first:")
	for _, r := range revenue(orders) {
		fmt.Printf("  %s %7s\n", r.Country, euros(r.Cents))
	}

	var top []string
	for _, o := range largest(orders, 3) {
		top = append(top, fmt.Sprintf("#%d (%s)", o.ID, euros(o.Cents)))
	}
	fmt.Println("three largest paid orders:", strings.Join(top, ", "))

	ctx := context.Background()
	s := &service{}
	cs, err := customers(ctx, s, orders, 4)
	var names []string
	for _, c := range cs {
		names = append(names, c.Name)
	}
	fmt.Println("customers, 4 lookups at a time:", strings.Join(names, " "), err)
	fmt.Println("most lookups in flight at once:", s.maxInFlight.Load())

	failing := &service{failID: 7}
	cs, err = customers(ctx, failing, orders, 4)
	fmt.Printf("with lookup 7 failing: %d customers, error: %v\n", len(cs), err)
	fmt.Println("goroutines still running:", runtime.NumGoroutine())
}
