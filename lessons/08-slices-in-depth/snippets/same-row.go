package main

import "fmt"

func main() {
	row := make([]int, 3)
	grid := [][]int{row, row, row} // three views of one row
	grid[0][0] = 7
	fmt.Println("shared:", grid)

	fresh := make([][]int, 3)
	for i := range fresh {
		fresh[i] = make([]int, 3) // a new row each time
	}
	fresh[0][0] = 7
	fmt.Println("fresh: ", fresh)
}
