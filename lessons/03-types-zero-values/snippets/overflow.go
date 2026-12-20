package main

import (
	"fmt"
	"math"
)

func main() {
	var small int8 = 127
	small++
	fmt.Println("int8 127 + 1:", small)

	var stock uint = 2
	stock -= 3
	fmt.Println("uint 2 - 3:", stock)

	big := math.MaxInt64
	big++
	fmt.Println("MaxInt64 + 1:", big)
}
