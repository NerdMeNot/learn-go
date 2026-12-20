package main

import "fmt"

const huge = 1 << 100 // far beyond int64, and fine as a constant
const tenth = 0.1

func main() {
	fmt.Println("huge >> 98:", huge>>98) // the result fits in an int, so it can be used
	fmt.Println("tenth * 3 == 0.3:", tenth*3 == 0.3)

	t := tenth // now a float64 variable, rounded to binary
	fmt.Println("t * 3 == 0.3:", t*3 == 0.3, " t * 3:", t*3)
}
