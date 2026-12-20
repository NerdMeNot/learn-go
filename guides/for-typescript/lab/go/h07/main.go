// The TypeScript habit: slice() makes a new array, so pushing to it is safe.
package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	b := a[:2]
	b = append(b, 99)
	fmt.Println("a:", a)
	fmt.Println("b:", b)
}
