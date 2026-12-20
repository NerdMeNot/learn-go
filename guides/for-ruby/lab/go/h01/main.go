package main

import "fmt"

func main() {
	// any holds a value of any type, but to use it you must say which type it is.
	values := []any{1, "2", 3.5}
	for _, v := range values {
		n := v.(int) // a type assertion: panics if v is not an int
		fmt.Println(n * 2)
	}
}
