package main

import "fmt"

type User struct {
	Name string
}

func main() {
	var u *User // a pointer's zero value: nil, pointing at nothing
	fmt.Println("u is nil:", u == nil)
	fmt.Println("name:", u.Name)
}
