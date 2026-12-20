package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	p := Point{X: 1, Y: 2}
	q := p // q is a copy of every field
	q.X = 10

	fmt.Println("p:", p)
	fmt.Println("q:", q)
	fmt.Printf("p with names: %+v\n", p)
	fmt.Println("p == Point{1, 2}:", p == Point{1, 2})
}
