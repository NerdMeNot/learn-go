package main

import "fmt"

type User struct{ Name string }

// The Go way: say "maybe not found" in the result, and check it.
func find(name string) (User, bool) {
	if name == "ana" {
		return User{Name: "ana"}, true
	}
	return User{}, false
}

func main() {
	u, ok := find("bo")
	if !ok {
		fmt.Println("no user bo")
		return
	}
	fmt.Println(u.Name)
}
