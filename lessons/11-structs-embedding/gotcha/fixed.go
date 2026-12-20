package main

import "fmt"

type User struct {
	Name   string
	Active bool
}

func main() {
	users := []User{{Name: "ana"}, {Name: "bo"}}
	for i := range users {
		users[i].Active = true // change the element in the slice, not a copy
	}
	fmt.Println(users)
}
