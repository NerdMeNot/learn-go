package main

import "fmt"

type Event struct {
	Name string
	Data any // any type at all: the compiler cannot know if it compares
}

func main() {
	a := Event{"click", 1}
	b := Event{"click", 1}
	fmt.Println("ints:", a == b)

	c := Event{"drop", []string{"a.txt"}}
	d := Event{"drop", []string{"a.txt"}}
	fmt.Println("slices:", c == d)
}
