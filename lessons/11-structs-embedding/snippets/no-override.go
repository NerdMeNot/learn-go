package main

import "fmt"

type Address struct {
	City string
}

func (a Address) Title() string { return a.City }

func (a Address) Envelope() string {
	return "To: " + a.Title() // always Address's Title
}

type Contact struct {
	Name string
	Address
}

func (c Contact) Title() string { return c.Name + ", " + c.City }

func main() {
	c := Contact{Name: "Ana", Address: Address{City: "Lisbon"}}
	fmt.Println(c.Title())
	fmt.Println(c.Envelope())
}
