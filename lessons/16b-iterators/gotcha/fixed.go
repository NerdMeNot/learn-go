package main

import (
	"fmt"
	"iter"
)

type Tree struct {
	Left, Right *Tree
	Val         int
}

// All walks the tree in order: left, node, right.
func (t *Tree) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		t.walk(yield)
	}
}

// walk reports whether to keep going, so a stop deep down reaches the top.
func (t *Tree) walk(yield func(int) bool) bool {
	if t == nil {
		return true
	}
	return t.Left.walk(yield) && yield(t.Val) && t.Right.walk(yield)
}

func main() {
	//        4
	//      2   6
	//     1 3 5 7
	tree := &Tree{Val: 4,
		Left:  &Tree{Val: 2, Left: &Tree{Val: 1}, Right: &Tree{Val: 3}},
		Right: &Tree{Val: 6, Left: &Tree{Val: 5}, Right: &Tree{Val: 7}},
	}
	for v := range tree.All() {
		if v > 2 {
			break
		}
		fmt.Println("v:", v)
	}
	fmt.Println("done")
}
