package main

import (
	"fmt"
	"maps"
	"sort"
)

func main() {
	stock := map[string]int{"pears": 3, "apples": 5, "plums": 0}
	names := maps.Keys(stock)
	sort.Strings(names)
	fmt.Println(names)
}
