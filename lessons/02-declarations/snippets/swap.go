package main

import "fmt"

func main() {
	red, blue := 10, 7
	fmt.Println("red:", red, "blue:", blue)

	red, blue = blue, red
	fmt.Println("red:", red, "blue:", blue)
}
