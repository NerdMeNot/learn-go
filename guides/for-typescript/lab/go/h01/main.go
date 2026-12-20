// The TypeScript habit: strict mode makes you handle undefined, so you stop thinking about it.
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
