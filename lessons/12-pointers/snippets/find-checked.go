package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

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
	for _, name := range []string{"Ana", "Cy"} {
		if c := find(contacts, name); c != nil {
			fmt.Println(name, "is", c.Age)
		} else {
			fmt.Println(name, "not found")
		}
	}
}
