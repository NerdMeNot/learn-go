// The Go way: the varying part is an interface, passed in.
package main

import "fmt"

type Sounder interface{ Sound() string }

func Describe(s Sounder) string { return "it says " + s.Sound() }

type Dog struct{}

func (Dog) Sound() string { return "woof" }

type Cat struct{}

func (Cat) Sound() string { return "meow" }

func main() {
	fmt.Println(Describe(Dog{}))
	fmt.Println(Describe(Cat{}))
}
