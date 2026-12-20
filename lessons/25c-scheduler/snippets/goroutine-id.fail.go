package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("I am goroutine", runtime.Goid())
}
