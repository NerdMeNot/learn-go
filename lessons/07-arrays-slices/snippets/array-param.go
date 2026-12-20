package main

import "fmt"

func fixMonday(week [7]int) {
	week[0] = 5000
	fmt.Println("inside: ", week)
}

func main() {
	week := [7]int{4200, 8100, 3000, 5500, 7000, 9000, 2500}
	fixMonday(week)
	fmt.Println("outside:", week)
}
