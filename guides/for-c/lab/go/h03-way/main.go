package main

import "fmt"

func main() {
	nums := []int{10, 20, 30}
	sum := 0
	// A slice knows its length; index it or range over it.
	for _, n := range nums {
		sum += n
	}
	fmt.Println("sum =", sum)

	// A sub-slice does the job of a pointer into the middle of an array.
	rest := nums[1:]
	fmt.Println("rest =", rest, "len", len(rest))
}
