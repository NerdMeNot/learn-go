package main

import "fmt"

func largestInt(xs []int) int {
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best
}

func largestFloat(xs []float64) float64 {
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best
}

func main() {
	fmt.Println("points:", largestInt([]int{30, 90, 40}))
	fmt.Println("best jump:", largestFloat([]float64{4.2, 5.1}))
}
