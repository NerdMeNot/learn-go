package main

import (
	"fmt"
	"math"
	"slices"
)

func main() {
	fmt.Println(min(1.0, math.NaN()))
	fmt.Println(slices.Max([]float64{1, math.NaN(), 3}))
}
