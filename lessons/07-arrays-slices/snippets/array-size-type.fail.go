package main

import "fmt"

func total(week [7]int) int {
	sum := 0
	for _, steps := range week {
		sum += steps
	}
	return sum
}

func main() {
	workdays := [5]int{4200, 8100, 3000, 5500, 7000}
	fmt.Println(total(workdays))
}
