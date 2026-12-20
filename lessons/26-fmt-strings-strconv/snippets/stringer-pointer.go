package main

import "fmt"

type Point struct{ X, Y int }

// String has a pointer receiver, so only a *Point has it.
func (p *Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

func main() {
	p := Point{1, 2}
	fmt.Println("value:  ", p)  // a Point has no String method
	fmt.Println("pointer:", &p) // a *Point does
}
