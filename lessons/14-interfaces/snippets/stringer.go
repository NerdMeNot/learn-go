package main

import "fmt"

type Email struct{ To string }

func (e Email) String() string { return "email for " + e.To }

func main() {
	e := Email{"ana@example.com"}
	fmt.Println(e)
}
