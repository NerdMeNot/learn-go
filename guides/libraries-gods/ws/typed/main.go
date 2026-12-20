package main

import (
	"cmp"
	"fmt"

	"github.com/emirpasic/gods/v2/maps/treemap"
	"github.com/emirpasic/gods/v2/trees/binaryheap"
)

type task struct {
	name string
	due  int // day of the month
}

func main() {
	grades := treemap.New[int, string]()
	grades.Put(90, "A")
	grades.Put(0, "F")
	grades.Put(65, "C")
	grades.Put(80, "B")
	grades.Put(50, "D")

	for _, score := range []int{49, 100, -5} {
		_, grade, ok := grades.Floor(score)
		fmt.Printf("score %3d -> %q (found: %v)\n", score, grade, ok)
	}

	todo := binaryheap.NewWith(func(a, b task) int {
		return cmp.Compare(a.due, b.due)
	})
	todo.Push(task{"pay rent", 1}, task{"file taxes", 15}, task{"renew passport", 9}, task{"call mum", 3})
	for !todo.Empty() {
		next, _ := todo.Pop()
		fmt.Println(next.name)
	}
}
