package main

import "fmt"

type User struct {
	Name string
}

func main() {
	u := &User{Name: "ada"}
	keep := u
	// There is no free. Dropping one pointer does not end the value: it lives
	// as long as something can still reach it.
	u = nil
	fmt.Println("u is nil:", u == nil)
	fmt.Println("keep.Name =", keep.Name)
}
