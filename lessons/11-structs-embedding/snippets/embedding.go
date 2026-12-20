package main

import "fmt"

type Address struct {
	City    string
	Country string
}

func (a Address) Label() string {
	return a.City + ", " + a.Country
}

type Contact struct {
	Name    string
	Address // embedded: no field name, only the type
}

func main() {
	c := Contact{Name: "Ana", Address: Address{City: "Lisbon", Country: "PT"}}
	fmt.Println(c.City)         // promoted from Address
	fmt.Println(c.Address.City) // the long way
	fmt.Println(c.Label())      // a promoted method
}
