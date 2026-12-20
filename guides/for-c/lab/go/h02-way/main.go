package main

import "fmt"

type User struct {
	Name string
	Age  int
}

var users = []User{{"ada", 36}, {"linus", 29}}

// find says whether it found the user in a second result, the "comma ok" form.
func find(name string) (User, bool) {
	for _, u := range users {
		if u.Name == name {
			return u, true
		}
	}
	return User{}, false
}

func main() {
	for _, name := range []string{"ada", "grace"} {
		u, ok := find(name)
		if !ok {
			fmt.Println(name, "not found")
			continue
		}
		fmt.Println(name, "age", u.Age)
	}
}
