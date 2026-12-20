package main

import "fmt"

func main() {
	var count int    // declared with its type, starts at 0
	var name = "Ada" // the type comes from the value: string
	city := "London" // the short form, inside functions only

	x, y := 1, 2 // two new variables at once
	x, y = y, x  // a swap: both values on the right are read first

	count = count + 1
	fmt.Println("count:", count)
	fmt.Println("name:", name, "city:", city)
	fmt.Println("x:", x, "y:", y)
}
