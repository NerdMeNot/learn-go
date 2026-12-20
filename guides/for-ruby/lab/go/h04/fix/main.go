package main

import "fmt"

type User struct {
	Name string
}

var users = map[string]*User{"ana": {Name: "ana"}}

// find says whether it found the user, so the caller has to look.
func find(name string) (*User, bool) {
	u, ok := users[name]
	return u, ok
}

func main() {
	for _, name := range []string{"ana", "bob"} {
		u, ok := find(name)
		if !ok {
			fmt.Println("no user", name)
			continue
		}
		fmt.Println(u.Name)
	}
}
