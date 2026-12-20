package main

import (
	"cmp"
	"fmt"
)

func Largest[T cmp.Ordered](xs []T) T {
	best := xs[0]
	for _, x := range xs[1:] {
		best = max(best, x)
	}
	return best
}

type Picker struct {
	pick func([]int) int
}

func pickerFor() func([]float64) float64 {
	return Largest // T inferred from the function's result type
}

func main() {
	var f func([]string) string = Largest // from the variable's type
	p := Picker{pick: Largest}            // from the field's type (new in Go 1.27)
	ch := make(chan func([]int) int, 1)
	ch <- Largest // from the channel's element type (new in Go 1.27)

	fmt.Println(f([]string{"b", "c", "a"}), p.pick([]int{3, 9}), pickerFor()([]float64{0.5, 2}), (<-ch)([]int{7, 1}))
}
