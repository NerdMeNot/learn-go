package main

import (
	"errors"
	"fmt"
	"math"
)

var errDivZero = errors.New("division by zero")

// Check the divisor and the range yourself, and return an error.
func div(a, b int32) (int32, error) {
	if b == 0 {
		return 0, errDivZero
	}
	return a / b, nil
}

func add(a, b int32) (int32, bool) {
	sum := int64(a) + int64(b)
	if sum > math.MaxInt32 || sum < math.MinInt32 {
		return 0, false
	}
	return int32(sum), true
}

func main() {
	if _, ok := add(math.MaxInt32, 1); !ok {
		fmt.Println("add: overflows int32")
	}
	if _, err := div(10, 0); err != nil {
		fmt.Println("div:", err)
	}
}
