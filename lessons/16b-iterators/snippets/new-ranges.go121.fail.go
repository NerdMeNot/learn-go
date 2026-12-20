package main

import "fmt"

func countdown(yield func(int) bool) {
	for n := 3; n > 0; n-- {
		if !yield(n) {
			return
		}
	}
}

func main() {
	for i := range 3 { // new in Go 1.22
		fmt.Println(i)
	}
	for n := range countdown { // new in Go 1.23
		fmt.Println(n)
	}
}
