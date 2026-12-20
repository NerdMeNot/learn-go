package main

import "fmt"

type Contact struct {
	Name  string
	Phone string
}

func newPhone(c Contact) {
	c.Phone = "555-9999"
}

func main() {
	a := Contact{Name: "Ana", Phone: "555-0101"}

	b := a
	b.Name = "Bo"
	newPhone(a)

	fmt.Printf("a: %+v\n", a)
	fmt.Printf("b: %+v\n", b)
}
