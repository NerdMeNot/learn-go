package main

import "fmt"

func main() {
	name, count := "apples", 3

	fmt.Printf("you bought %d %s\n", name, count) // swapped
	fmt.Printf("%d %s\n", count)                  // one missing
}
