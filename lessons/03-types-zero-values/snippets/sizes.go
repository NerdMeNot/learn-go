package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	fmt.Println("int8: ", math.MinInt8, "to", math.MaxInt8)
	fmt.Println("int32:", math.MinInt32, "to", math.MaxInt32)
	fmt.Println("int64:", math.MinInt64, "to", math.MaxInt64)
	fmt.Println("int is", strconv.IntSize, "bits here")
}
