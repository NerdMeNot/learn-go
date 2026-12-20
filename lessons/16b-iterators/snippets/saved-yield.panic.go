package main

import "fmt"

var later func(int) bool

// keep stores yield to call it after the loop has finished.
func keep(yield func(int) bool) {
	later = yield
	yield(1)
}

func main() {
	for x := range keep {
		fmt.Println("x:", x)
	}
	fmt.Println("loop over")
	later(2)
}
