package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

func birthday(c *Contact) {
	c.Age++
}

func main() {
	ana := Contact{Name: "Ana", Age: 30}
	birthday(&ana)
	fmt.Println(ana.Name, "is", ana.Age)
}
