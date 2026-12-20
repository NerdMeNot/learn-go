package main

import "fmt"

type User struct{ name string }

func (u *User) Greeting() string { return "hello, " + u.name }

func find(id int) *User {
	if id == 1 {
		return &User{name: "Ana"}
	}
	return nil // not found
}

func main() {
	fmt.Println(find(1).Greeting())
	fmt.Println(find(2).Greeting())
}
