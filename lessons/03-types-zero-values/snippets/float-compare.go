package main

import (
	"fmt"
	"math"
)

func main() {
	a, b := 0.1, 0.2

	fmt.Println("a + b:", a+b)
	fmt.Println("equal to 0.3?", a+b == 0.3)
	fmt.Println("close to 0.3?", math.Abs(a+b-0.3) < 1e-9)
}
