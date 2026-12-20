package main

import (
	"fmt"
	"slices"
)

func main() {
	ids := []int{1, 2, 3}
	var id int64 = 2
	fmt.Println(slices.Contains(ids, id)) // the generic version checks the types
}
