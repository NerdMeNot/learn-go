package main

import "fmt"

type Contact struct {
	Name string
	Tags []string
}

func main() {
	a := Contact{Name: "Ana", Tags: []string{"family"}}

	b := a
	b.Name = "Bo"
	b.Tags[0] = "work"

	fmt.Println("a:", a.Name, a.Tags)
	fmt.Println("b:", b.Name, b.Tags)
}
