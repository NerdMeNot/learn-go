package main

import "fmt"

func main() {
	week := [7]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

	midweek := week[2:4]
	fmt.Println(midweek, "len:", len(midweek), "cap:", cap(midweek))

	longer := midweek[:4] // stretch it, using the room it has
	fmt.Println(longer, "len:", len(longer), "cap:", cap(longer))
}
