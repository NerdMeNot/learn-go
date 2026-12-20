package main

import "fmt"

// greet returns a greeting. The type comes after the name.
func greet(name string) string {
	return "Hello, " + name + "!"
}

// divide returns two results: the quotient and the remainder.
func divide(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	fmt.Println(greet("Ada"))

	total := 0
	for n := 1; n <= 4; n++ {
		total += n
	}
	fmt.Println("total:", total)

	q, r := divide(17, 5)
	fmt.Printf("17 / 5 = %d remainder %d\n", q, r)

	names := []string{"Ada", "Grace"}
	for i, name := range names {
		if i > 0 {
			fmt.Println("then", name)
		} else {
			fmt.Println("first", name)
		}
	}
}
