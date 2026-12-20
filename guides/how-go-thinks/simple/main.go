package main

import "fmt"

func main() {
	scores := []int{72, 95, 58, 88, 64}

	// No map/filter/reduce chain and no ternary operator: a loop and an if say it.
	passed, total := 0, 0
	for _, s := range scores {
		total += s
		if s >= 60 {
			passed++
		}
	}
	fmt.Printf("%d of %d passed, average %.1f\n", passed, len(scores), float64(total)/float64(len(scores)))
}
