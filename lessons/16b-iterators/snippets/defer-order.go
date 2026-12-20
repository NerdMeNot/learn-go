package main

import "fmt"

func numbers(yield func(int) bool) {
	defer fmt.Println("iterator: deferred cleanup")
	for i := 1; i <= 3; i++ {
		if !yield(i) {
			return
		}
	}
}

func find(want int) string {
	defer fmt.Println("find: deferred, returns")
	for n := range numbers {
		defer fmt.Println("body: deferred for", n)
		if n == want {
			return fmt.Sprint("found ", n) // a return inside the loop body
		}
	}
	return "not found"
}

func main() {
	fmt.Println("result:", find(2))
}
