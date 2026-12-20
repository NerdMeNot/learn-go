package main

import (
	"fmt"

	"github.com/NerdMeNot/catena"
)

func main() {
	countries := catena.FromSlice(orders).Map(func(o Order) string { return o.Country })
	// Distinct needs comparable elements, so it is a package function, not a method.
	fmt.Println(countries.Distinct().Collect())
}
