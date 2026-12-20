package main

import "fmt"

func main() {
	nums := []int{10, 20, 30}
	p := &nums[0]
	fmt.Println(*(p + 1))
}
