package main

import (
	"context"
	"fmt"
)

func main() {
	root, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()
	a, cancelA := context.WithCancel(root)
	defer cancelA()
	b, cancelB := context.WithCancel(root)
	defer cancelB()
	a1, cancelA1 := context.WithCancel(a)
	defer cancelA1()

	cancelA() // cancel one branch
	fmt.Println("after cancelling a:")
	fmt.Println("  root:", root.Err())
	fmt.Println("  a:   ", a.Err())
	fmt.Println("  a1:  ", a1.Err(), "(a's child)")
	fmt.Println("  b:   ", b.Err(), "(a's sibling)")

	cancelRoot() // cancel the whole tree
	fmt.Println("after cancelling root:")
	fmt.Println("  b:   ", b.Err())
}
