package main

import "fmt"

// The same habit in Go: indexing one past the end. Go checks every index.
func main() {
	v := []int{10, 20, 30}
	i := 3
	fmt.Println("v[3] =", v[i])
}
