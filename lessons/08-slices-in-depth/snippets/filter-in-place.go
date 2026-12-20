package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	kept := nums[:0] // length 0, same array: reuses nums's memory
	for _, n := range nums {
		if n%2 == 0 {
			kept = append(kept, n)
		}
	}
	fmt.Println("kept:", kept)
	fmt.Println("nums:", nums) // overwritten from the front
}
