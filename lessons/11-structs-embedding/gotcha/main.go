package main

import "fmt"

type User struct {
	Name   string
	Active bool
}

func main() {
	users := []User{{Name: "ana"}, {Name: "bo"}}
	for _, u := range users {
		u.Active = true
	}
	fmt.Println(users)
}
