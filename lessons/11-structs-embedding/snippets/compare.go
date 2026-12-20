package main

import "fmt"

type Contact struct {
	Name  string
	Phone string
}

func main() {
	a := Contact{"Ana", "555-0101"}
	b := Contact{"Ana", "555-0101"}
	fmt.Println("a == b:", a == b)

	b.Phone = "555-9999"
	fmt.Println("a == b:", a == b)
}
