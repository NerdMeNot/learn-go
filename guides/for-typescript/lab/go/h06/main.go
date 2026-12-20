// The TypeScript habit: a variable holds a reference to the object.
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	ana := User{Name: "ana", Age: 30}
	other := ana
	other.Age = 99
	fmt.Println(ana.Age, other.Age)

	team := []User{ana}
	for _, u := range team {
		u.Age++
	}
	fmt.Println(team[0].Age)
}
