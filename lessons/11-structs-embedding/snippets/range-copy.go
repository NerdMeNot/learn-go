package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

func main() {
	contacts := []Contact{{Name: "Ana", Age: 30}, {Name: "Bo", Age: 25}}

	for _, c := range contacts {
		c.Age++ // everyone has a birthday
	}
	fmt.Println(contacts)
}
