// The Java habit: a variable holds a reference to an object.
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func birthday(u User) { u.Age++ }

func main() {
	ana := User{Name: "ana", Age: 30}
	birthday(ana)
	fmt.Println("after birthday:", ana.Age)
	other := ana
	other.Age = 99
	fmt.Println("after other.Age = 99:", ana.Age)
}
