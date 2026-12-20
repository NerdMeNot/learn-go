package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var total atomic.Int64
	total++ // an atomic type has methods, not operators
	fmt.Println(total.Load())
}
