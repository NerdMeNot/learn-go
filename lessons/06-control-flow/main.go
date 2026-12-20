package main

import "fmt"

func main() {
	for i := 0; i < 3; i++ { // the C-style loop
		fmt.Print(i, " ")
	}
	fmt.Println()

	n := 1
	for n < 100 { // a "while" loop
		n *= 3
	}
	fmt.Println("n:", n)

	for i, word := range []string{"go", "is", "fun"} { // a "for each"
		fmt.Println(i, word)
	}

	if size := len("gopher"); size > 5 { // if, with a short statement first
		fmt.Println("long word:", size)
	}

	for _, day := range []string{"sat", "mon"} {
		switch day { // no break needed: a case never falls through
		case "sat", "sun":
			fmt.Println(day, "weekend")
		default:
			fmt.Println(day, "weekday")
		}
	}
}
