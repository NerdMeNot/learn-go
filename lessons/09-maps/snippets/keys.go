package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	// Any comparable type can be a key: structs and arrays of comparable parts.
	grid := map[Point]string{{0, 0}: "start", {2, 3}: "treasure"}
	fmt.Println(grid[Point{2, 3}])

	pairs := map[[2]string]int{{"ana", "bo"}: 3}
	fmt.Println(pairs[[2]string{"ana", "bo"}])
}
