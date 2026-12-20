package main

import "fmt"

func main() {
	name, count := "apples", 3

	fmt.Println("you bought", count, name)
	fmt.Printf("you bought %d %s\n", count, name)

	line := fmt.Sprintf("%s: %d", name, count)
	fmt.Printf("%q\n", line)
}
