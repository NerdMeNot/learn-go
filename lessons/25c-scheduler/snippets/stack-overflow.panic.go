package main

import "fmt"

// depth has no base case: every call makes one more.
func depth(n int) int {
	return depth(n+1) + 1
}

func main() {
	fmt.Println(depth(0))
}
