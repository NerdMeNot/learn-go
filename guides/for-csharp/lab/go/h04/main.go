package main

import "fmt"

// Go has no class/struct split. Every struct is a value, like a C# struct.
type Point struct{ X int }

type Person struct{ Age int }

func main() {
	a := Point{X: 1}
	b := a // a copy of the whole struct
	b.X = 99
	fmt.Println("a.X =", a.X)

	// range hands out a copy of each element, so p.Age++ changes the copy.
	people := []Person{{Age: 30}, {Age: 40}}
	for _, p := range people {
		p.Age++
	}
	fmt.Println("ages:", people[0].Age, people[1].Age)
}
