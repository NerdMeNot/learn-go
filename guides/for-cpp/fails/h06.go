package main

import "fmt"

// The same habit in Go: two functions named greet.
func greet(name string, greeting string) string {
	return greeting + ", " + name
}

func greet(times int) string {
	return fmt.Sprint("hi x", times)
}

func main() {
	fmt.Println(greet("ana"))
	fmt.Println(greet(3))
}
