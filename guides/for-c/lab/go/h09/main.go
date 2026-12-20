package main

import (
	"fmt"
	"math"
	"os"
)

func main() {
	one := int32(len(os.Args))      // 1: no arguments are passed
	zero := int32(len(os.Args) - 1) // 0

	big := int32(math.MaxInt32)
	fmt.Println("MaxInt32 + 1 =", big+one) // defined: it wraps
	fmt.Println("10 / 0 =", 10/zero)       // defined: it panics
}
