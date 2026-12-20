package main

import "fmt"

func main() {
	scores := []int{90, 85, 77}
	total := 0
	// The same off-by-one: <= instead of <.
	for i := 0; i <= len(scores); i++ {
		fmt.Printf("scores[%d] = %d\n", i, scores[i])
		total += scores[i]
	}
	fmt.Println("total =", total)
}
