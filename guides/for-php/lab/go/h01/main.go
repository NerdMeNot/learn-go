package main

import "fmt"

func main() {
	qty := "10" // from a form field, say
	total := qty + 5
	fmt.Println(total)

	if qty {
		fmt.Println("has a quantity")
	}
}
