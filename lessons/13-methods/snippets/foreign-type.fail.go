package main

import "fmt"

// int belongs to the language, not to this package.
func (n int) Double() int { return n * 2 }

func main() {
	fmt.Println(3)
}
