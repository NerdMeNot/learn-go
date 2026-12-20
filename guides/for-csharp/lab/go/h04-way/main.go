package main

import "fmt"

type Point struct{ X int }

type Person struct{ Age int }

func main() {
	// The Go way: ask for sharing where you want it, with a pointer.
	a := Point{X: 1}
	b := &a
	b.X = 99
	fmt.Println("a.X =", a.X)

	// Change the element in the slice by its index (or keep []*Person).
	people := []Person{{Age: 30}, {Age: 40}}
	for i := range people {
		people[i].Age++
	}
	fmt.Println("ages:", people[0].Age, people[1].Age)
}
