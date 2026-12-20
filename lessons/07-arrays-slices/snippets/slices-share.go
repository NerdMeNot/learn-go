package main

import "fmt"

func main() {
	week := [7]int{4200, 8100, 3000, 5500, 7000, 9000, 2500}
	weekend := week[5:7] // Saturday and Sunday
	fmt.Println("weekend:", weekend)

	weekend[0] = 12000
	fmt.Println("weekend:", weekend)
	fmt.Println("week:   ", week)
}
