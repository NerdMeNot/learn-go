package main

import "fmt"

type Contact struct {
	Name  string
	Phone string
	Age   int
}

func main() {
	a := Contact{Name: "Ana", Phone: "555-0101", Age: 30}
	fmt.Println(a.Name, "is", a.Age)

	a.Age = 31 // write a field
	fmt.Printf("%+v\n", a)
}
