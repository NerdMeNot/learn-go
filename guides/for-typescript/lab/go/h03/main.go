// The TypeScript habit: a subclass overrides a method the base class calls.
package main

import "fmt"

type Animal struct{}

func (Animal) Sound() string      { return "..." }
func (a Animal) Describe() string { return "it says " + a.Sound() }

type Dog struct{ Animal }

func (Dog) Sound() string { return "woof" }

func main() {
	d := Dog{}
	fmt.Println(d.Sound())
	fmt.Println(d.Describe())
}
