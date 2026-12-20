package main

import "fmt"

// The Go way: the varying part is an interface, and Describe is a function of
// anything that has a Sound method.
type Sounder interface{ Sound() string }

type Dog struct{}

func (Dog) Sound() string { return "woof" }

type Cat struct{}

func (Cat) Sound() string { return "meow" }

func Describe(s Sounder) string { return "It says " + s.Sound() }

func main() {
	fmt.Println(Describe(Dog{}))
	fmt.Println(Describe(Cat{}))
}
