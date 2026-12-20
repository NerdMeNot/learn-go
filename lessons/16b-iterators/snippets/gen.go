package main

import "fmt"

func numbers(yield func(int) bool) {
	defer fmt.Println("iterator: cleanup")
	for i := 1; i <= 3; i++ {
		fmt.Println("iterator: yielding", i)
		if !yield(i) {
			return
		}
	}
}

func main() {
	g := numbers
	for n := range g {
		fmt.Println("loop got", n)
		if n == 2 {
			break
		}
	}
	fmt.Println("after the loop")
	fmt.Println("second loop over the same iterator:")
	for n := range g {
		fmt.Println("loop got", n)
		if n == 1 {
			break
		}
	}
	fmt.Println("end of program")
}
