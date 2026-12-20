package main

import "fmt"

// scale turns scores into percentages of the highest one, in a new slice.
func scale(scores ...int) []int {
	top := 0
	for _, s := range scores {
		top = max(top, s)
	}
	pct := make([]int, len(scores))
	for i, s := range scores {
		pct[i] = s * 100 / top
	}
	return pct
}

func main() {
	raw := []int{30, 45, 60}
	pct := scale(raw...)
	fmt.Println("pct:", pct)
	fmt.Println("raw:", raw)
}
