package main

import (
	"cmp"
	"fmt"
)

// T is a blank for a type. cmp.Ordered says it can be compared with < and >.
func Largest[T cmp.Ordered](xs []T) T {
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best
}

func main() {
	fmt.Println("points:", Largest([]int{30, 90, 40}))
	fmt.Println("best jump:", Largest([]float64{4.2, 5.1}))
	fmt.Println("name:", Largest([]string{"pia", "bo", "ana"}))
}
