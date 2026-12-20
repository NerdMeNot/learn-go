package main

import (
	"fmt"
	"os"
)

func divide(a, b int) int { return a / b }

// The same in Go: integer division by zero always panics.
func main() {
	zero := len(os.Args) - 1 // 0 when run with no arguments
	fmt.Println("10 / 0 =", divide(10, zero))
}
