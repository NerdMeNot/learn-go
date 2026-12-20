package main

import "fmt"

type Speaker interface{ Speak() string }

type Dog struct{ Name string }

func (d *Dog) Speak() string { return d.Name + " says woof" }

func main() {
	var s Speaker = Dog{Name: "Rex"}
	fmt.Println(s.Speak())
}
