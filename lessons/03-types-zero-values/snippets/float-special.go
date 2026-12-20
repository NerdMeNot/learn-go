package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("written straight in:", 0.1+0.2 == 0.3)

	zero := 0.0
	fmt.Println("1 / zero:", 1/zero)

	nan := zero / zero
	fmt.Println("NaN == NaN:", nan == nan)
	fmt.Println("IsNaN:", math.IsNaN(nan))
}
