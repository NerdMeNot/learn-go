package main

import "fmt"

// The Go way: the varying part is an interface, and the shared code is a
// function that takes it.
type Sounder interface{ Sound() string }

type Dog struct{}

func (Dog) Sound() string { return "woof" }

type Cat struct{}

func (Cat) Sound() string { return "meow" }

func Describe(s Sounder) string { return "It says " + s.Sound() }

func main() {
	for _, s := range []Sounder{Dog{}, Cat{}} {
		fmt.Println(Describe(s))
	}
}
