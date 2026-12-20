package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"pear": 4, "apple": 3, "kiwi": 10}
	for _, fruit := range slices.Sorted(maps.Keys(stock)) {
		fmt.Println(fruit, stock[fruit])
	}
}
