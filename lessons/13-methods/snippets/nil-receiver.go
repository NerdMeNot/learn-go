package main

import "fmt"

type Node struct {
	value int
	next  *Node
}

// Len works on a nil *Node: a pointer method may be called on nil, and this
// one checks for it.
func (n *Node) Len() int {
	if n == nil {
		return 0
	}
	return 1 + n.next.Len()
}

func main() {
	var empty *Node
	list := &Node{1, &Node{2, nil}}
	fmt.Println("empty:", empty.Len())
	fmt.Println("list:", list.Len())
}
