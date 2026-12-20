package main

import "fmt"

func main() {
	var grid [2][3]int // an array of arrays: one block of 6 ints
	grid[1][2] = 5
	fmt.Println("grid:", grid)

	rows := make([][]int, 2) // a slice of slices: each row made separately
	for i := range rows {
		rows[i] = make([]int, i+2) // rows can differ in length
	}
	rows[1][2] = 5
	fmt.Println("rows:", rows)
}
