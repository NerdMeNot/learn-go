// The Go way: a pointer when you want to share, an index to change a slice element.
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	ana := User{Name: "ana", Age: 30}
	other := &ana
	other.Age = 99
	fmt.Println(ana.Age, other.Age)

	team := []User{ana}
	for i := range team {
		team[i].Age++
	}
	fmt.Println(team[0].Age)
}
