package main

import (
	"cmp"
	"fmt"

	"github.com/emirpasic/gods/v2/trees/binaryheap"
)

type task struct {
	name string
	tags []string
	due  int
}

func main() {
	todo := binaryheap.NewWith(func(a, b *task) int {
		return cmp.Compare(a.due, b.due)
	})
	todo.Push(&task{"file taxes", []string{"money"}, 15}, &task{"pay rent", []string{"home"}, 1})
	next, _ := todo.Pop()
	fmt.Println(next.name, next.tags)
}
