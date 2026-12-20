package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"apple": 0, "pear": 4, "kiwi": 0, "plum": 7}
	for k, n := range stock {
		if n == 0 {
			delete(stock, k) // allowed while ranging over the map
		}
	}
	fmt.Println(slices.Sorted(maps.Keys(stock)))
}
