package main

import (
	"fmt"

	"github.com/emirpasic/gods/maps/treemap"
	"github.com/emirpasic/gods/trees/binaryheap"
	"github.com/emirpasic/gods/utils"
)

type task struct {
	name string
	due  int // day of the month
}

func main() {
	// The lowest score that earns each grade, kept in key order.
	grades := treemap.NewWithIntComparator()
	grades.Put(90, "A")
	grades.Put(0, "F")
	grades.Put(65, "C")
	grades.Put(80, "B")
	grades.Put(50, "D")

	for it := grades.Iterator(); it.Next(); {
		fmt.Printf("%v:%v ", it.Key(), it.Value())
	}
	fmt.Println()

	// Floor: the entry with the largest key that is not above the score.
	for _, score := range []int{49, 50, 79, 100, -5} {
		_, grade := grades.Floor(score)
		fmt.Printf("score %3d -> %v\n", score, grade)
	}

	// Whatever is due soonest comes out first.
	todo := binaryheap.NewWith(func(a, b interface{}) int {
		return utils.IntComparator(a.(task).due, b.(task).due)
	})
	todo.Push(task{"pay rent", 1}, task{"file taxes", 15}, task{"renew passport", 9}, task{"call mum", 3})
	for !todo.Empty() {
		next, _ := todo.Pop()
		fmt.Println(next.(task).name)
	}
}
