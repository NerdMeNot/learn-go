package main

import "fmt"

func main() {
	var v any
	for _, v = range []any{42, "hi", 3.5, []int{1, 2}} {
		fmt.Printf("%-8T %v\n", v, v)
	}

	v = 42
	n := v.(int) // "I know this is an int, give it to me"
	fmt.Println("n + 1:", n+1)
}
