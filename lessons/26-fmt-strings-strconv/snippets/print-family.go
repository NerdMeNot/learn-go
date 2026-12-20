package main

import "fmt"

func main() {
	// Println: a space between every operand, and a newline.
	fmt.Println("a", 1, 2, "b")

	// Print and Sprint: a space only between two operands that are not strings.
	fmt.Print("a", 1, 2, "b", "\n")
	s := fmt.Sprint("total:", 3, 4)
	fmt.Printf("%q\n", s)

	// Sprintf formats into a string; Sprintln is Sprint with Println's spacing.
	msg := fmt.Sprintf("%s has %d items", "cart", 3)
	fmt.Printf("%q %q\n", msg, fmt.Sprintln("x", 1))
}
