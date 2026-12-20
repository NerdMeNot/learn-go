package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// find returns the user with that name, or nil when there is none.
func find(users []User, name string) *User {
	for i := range users {
		if users[i].Name == name {
			return &users[i]
		}
	}
	return nil
}

func main() {
	users := []User{{"ana", 30}, {"bo", 25}}
	fmt.Println("ana is", find(users, "ana").Age)
	fmt.Println("cy is", find(users, "cy").Age)
}
