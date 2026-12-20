package main

import "fmt"

type User struct{ Name string }

// find returns nil when there is no such user, like the C# method returning null.
func find(name string) *User {
	if name == "ana" {
		return &User{Name: "ana"}
	}
	return nil
}

func main() {
	u := find("bo")
	fmt.Println(u.Name)
}
