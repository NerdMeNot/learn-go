package main

import "fmt"

type User struct {
	Name string
	Age  int
}

var users = []User{{"ada", 36}, {"linus", 29}}

// find returns nil when there is no such user.
func find(name string) *User {
	for i := range users {
		if users[i].Name == name {
			return &users[i]
		}
	}
	return nil
}

func main() {
	u := find("grace")
	fmt.Println("looking up grace")
	fmt.Println("age", u.Age) // no check for nil
}
