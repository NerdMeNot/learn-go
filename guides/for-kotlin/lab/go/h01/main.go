// The Kotlin habit: "maybe no user" is a User?, and the compiler makes you check.
package main

import "fmt"

type User struct{ Name string }

func find(id int) *User {
	if id == 1 {
		return &User{Name: "ana"}
	}
	return nil
}

func main() {
	u := find(2)
	fmt.Println("hello,", u.Name)
}
