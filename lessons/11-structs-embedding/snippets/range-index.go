package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

func main() {
	contacts := []Contact{{Name: "Ana", Age: 30}, {Name: "Bo", Age: 25}}

	for i := range contacts {
		contacts[i].Age++ // the element itself
	}
	fmt.Println(contacts)
}
