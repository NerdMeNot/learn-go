package main

import "fmt"

type Address struct {
	City string
}

type Contact struct {
	Name string
	Address
}

func post(a Address) {
	fmt.Println("posting to", a.City)
}

func main() {
	c := Contact{Name: "Ana", Address: Address{City: "Lisbon"}}
	post(c)
}
