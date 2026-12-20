package main

import "fmt"

func Largest[T any](xs []T) T {
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best
}

func main() {
	fmt.Println(Largest([]int{30, 90, 40}))
}
