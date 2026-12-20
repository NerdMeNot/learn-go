package main

import "fmt"

type User struct {
	Name string
}

var users = map[string]*User{"ana": {Name: "ana"}}

func find(name string) *User {
	return users[name] // nil when there is no such user
}

func main() {
	fmt.Println(find("ana").Name)
	fmt.Println(find("bob").Name)
}
