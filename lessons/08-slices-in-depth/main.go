package main

import (
	"fmt"
	"slices"
)

func main() {
	var queue []string // nil, ready for append
	queue = append(queue, "a", "b", "c")
	fmt.Println("queue:", queue, "len:", len(queue))

	next := queue[0]
	queue = queue[1:] // drop the first element
	fmt.Println("next:", next, "rest:", queue)

	more := []string{"d", "e"}
	queue = append(queue, more...) // append a whole slice
	fmt.Println("queue:", queue)

	backup := slices.Clone(queue) // an independent copy
	queue[0] = "B"
	fmt.Println("queue:", queue, "backup:", backup)

	queue = slices.Delete(queue, 1, 2) // remove the element at index 1
	fmt.Println("after delete:", queue)
}
