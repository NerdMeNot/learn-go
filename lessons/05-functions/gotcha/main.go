package main

import "fmt"

// scale turns scores into percentages of the highest one.
func scale(scores ...int) []int {
	top := 0
	for _, s := range scores {
		top = max(top, s)
	}
	for i, s := range scores {
		scores[i] = s * 100 / top
	}
	return scores
}

func main() {
	raw := []int{30, 45, 60}
	pct := scale(raw...)
	fmt.Println("pct:", pct)
	fmt.Println("raw:", raw)
}
