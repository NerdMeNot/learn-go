// The Go way: pass a pointer when the function should change the caller's value.
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func birthday(u *User) { u.Age++ }

func main() {
	ana := User{Name: "ana", Age: 30}
	birthday(&ana)
	fmt.Println("after birthday:", ana.Age)
	other := &ana
	other.Age = 99
	fmt.Println("after other.Age = 99:", ana.Age)
}
