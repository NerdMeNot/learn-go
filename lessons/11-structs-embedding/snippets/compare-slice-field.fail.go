package main

import "fmt"

type Contact struct {
	Name string
	Tags []string
}

func main() {
	a := Contact{Name: "Ana", Tags: []string{"family"}}
	b := Contact{Name: "Ana", Tags: []string{"family"}}
	fmt.Println(a == b)
}
