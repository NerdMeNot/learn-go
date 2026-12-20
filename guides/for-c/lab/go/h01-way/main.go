package main

import "fmt"

func main() {
	scores := []int{90, 85, 77}
	total := 0
	// range gives each index and value once; there is no bound to get wrong.
	for i, s := range scores {
		fmt.Printf("scores[%d] = %d\n", i, s)
		total += s
	}
	fmt.Println("total =", total)
}
