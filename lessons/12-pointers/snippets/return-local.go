package main

import "fmt"

type Contact struct {
	Name string
}

func newContact(name string) *Contact {
	c := Contact{Name: name} // a local variable...
	return &c                // ...and its address leaves the function
}

func main() {
	a := newContact("Ana")
	b := newContact("Bo")
	fmt.Println(a.Name, b.Name)
}
