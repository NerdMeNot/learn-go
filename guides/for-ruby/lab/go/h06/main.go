package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	users := []User{{"ana", 31}, {"bob", 40}}
	for _, u := range users {
		u.Age++ // u is a copy of the element
	}
	fmt.Println(users)
}
