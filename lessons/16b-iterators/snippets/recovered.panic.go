package main

import "fmt"

// careful recovers from any panic, including one from the loop body.
func careful(yield func(int) bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("iterator recovered:", r)
		}
	}()
	for i := range 3 {
		if !yield(i) {
			return
		}
	}
}

func main() {
	for x := range careful {
		if x == 1 {
			panic("the body failed")
		}
		fmt.Println("x:", x)
	}
	fmt.Println("after the loop")
}
