package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	users := []User{{"ana", 31}, {"bob", 40}}
	for i := range users {
		users[i].Age++ // change the element itself
	}
	fmt.Println(users)
}
