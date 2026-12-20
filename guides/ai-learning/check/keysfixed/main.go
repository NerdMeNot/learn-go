package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"pears": 3, "apples": 5, "plums": 0}
	names := slices.Sorted(maps.Keys(stock))
	fmt.Println(names)
}
