package main

import "fmt"

// firstDays returns the first n days, trusting n to be small enough.
func firstDays(days []int, n int) []int {
	return days[:n]
}

func main() {
	days := []int{4200, 8100, 3000}
	fmt.Println(firstDays(days, 2))
	fmt.Println(firstDays(days, 5))
}
