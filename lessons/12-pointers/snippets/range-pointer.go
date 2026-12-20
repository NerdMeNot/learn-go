package main

import "fmt"

type Contact struct {
	Name string
}

func main() {
	contacts := []Contact{{"Ana"}, {"Bo"}}

	var wrong, right []*Contact
	for i, c := range contacts {
		wrong = append(wrong, &c)           // the address of the copy
		right = append(right, &contacts[i]) // the address of the element
	}

	wrong[0].Name = "Anna"
	right[1].Name = "Bob"
	fmt.Println(contacts)
}
