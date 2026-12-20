package main

import "fmt"

// The C# shapes, written in Go: a second Area with the same name, and a call that
// leaves out the greeting.
func greet(name string, greeting string) string { return greeting + ", " + name }

func area(side int) int { return side * side }

func area(width, height int) int { return width * height }

func main() {
	fmt.Println(greet("ana"))
	fmt.Println(area(2), area(2, 3))
}
