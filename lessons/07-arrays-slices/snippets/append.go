package main

import "fmt"

func main() {
	var days []int // no days yet
	fmt.Println(days, "len:", len(days))

	days = append(days, 4200)
	days = append(days, 8100, 3000)
	fmt.Println(days, "len:", len(days))

	blank := make([]int, 3) // three zeros, ready to fill
	fmt.Println(blank, "len:", len(blank))
}
