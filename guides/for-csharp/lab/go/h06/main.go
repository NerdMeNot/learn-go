package main

import "fmt"

type Animal struct{}

func (Animal) Sound() string { return "..." }

func (a Animal) Describe() string { return "It says " + a.Sound() }

// Dog embeds Animal, so Describe is promoted to Dog. Dog's Sound looks like an
// override, but Describe's receiver is the Animal inside the Dog.
type Dog struct{ Animal }

func (Dog) Sound() string { return "woof" }

func main() {
	d := Dog{}
	fmt.Println(d.Sound())
	fmt.Println(d.Describe())
}
