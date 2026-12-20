package main

import "fmt"

func fixFirst(days []int) {
	days[0] = 5000
}

func main() {
	week := [7]int{4200, 8100, 3000, 5500, 7000, 9000, 2500}
	fixFirst(week[:]) // a slice of the whole week
	fmt.Println(week)
}
