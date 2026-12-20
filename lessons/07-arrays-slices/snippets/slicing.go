package main

import "fmt"

func main() {
	week := [7]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	fmt.Println("week[1:3]:", week[1:3]) // from 1 up to, not including, 3
	fmt.Println("week[:5]: ", week[:5])  // the first five
	fmt.Println("week[5:]: ", week[5:])  // from 5 to the end
	fmt.Println("week[:]:  ", week[:])   // all of it
}
