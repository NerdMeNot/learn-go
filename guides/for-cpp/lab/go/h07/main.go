package main

import "fmt"

type Animal struct{}

func (Animal) Sound() string      { return "..." }
func (a Animal) Describe() string { return "It says " + a.Sound() }

// The same habit in Go: embed Animal and "override" Sound. Describe is
// promoted from Animal, and inside it the receiver is the Animal, so it calls
// Animal's Sound. There is no virtual dispatch through embedding.
type Dog struct{ Animal }

func (Dog) Sound() string { return "woof" }

func main() {
	d := Dog{}
	fmt.Println(d.Describe())
	fmt.Println(d.Sound())
}
