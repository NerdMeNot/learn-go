package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

// find returns the contact with that name, or nil when there is none.
func find(contacts []Contact, name string) *Contact {
	for i := range contacts {
		if contacts[i].Name == name {
			return &contacts[i]
		}
	}
	return nil
}

func main() {
	contacts := []Contact{{"Ana", 30}, {"Bo", 25}}
	fmt.Println("Ana is", find(contacts, "Ana").Age)
	fmt.Println("Cy is", find(contacts, "Cy").Age)
}
