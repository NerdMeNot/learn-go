package main

import "fmt"

func main() {
	week := [7]int{4200, 8100, 3000, 5500, 7000, 9000, 2500}
	plan := week // copies all seven numbers
	plan[0] = 10000
	fmt.Println("week:", week)
	fmt.Println("plan:", plan)
}
