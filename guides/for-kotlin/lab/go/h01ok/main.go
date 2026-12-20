// The Go way: check for nil, or return (value, ok) so the caller cannot miss it.
package main

import "fmt"

type User struct{ Name string }

func find(id int) (User, bool) {
	if id == 1 {
		return User{Name: "ana"}, true
	}
	return User{}, false
}

func main() {
	if u, ok := find(2); ok {
		fmt.Println("hello,", u.Name)
	} else {
		fmt.Println("no user 2")
	}
}
