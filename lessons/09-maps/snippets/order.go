package main

import "fmt"

func main() {
	stock := map[string]int{"apple": 3, "fig": 9, "kiwi": 10, "pear": 4, "plum": 7}
	// Three loops over the same map, with no changes in between.
	for range 3 {
		for fruit := range stock {
			fmt.Print(fruit, " ")
		}
		fmt.Println()
	}
}
