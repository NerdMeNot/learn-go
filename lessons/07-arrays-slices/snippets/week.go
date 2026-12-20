package main

import "fmt"

func main() {
	var week [7]int // seven whole numbers, one for each day
	week[0] = 4200  // Monday
	week[1] = 8100  // Tuesday
	fmt.Println("week:", week)
	fmt.Println("days:", len(week))
	fmt.Println("Tuesday:", week[1])
}
