package main

import "fmt"

func main() {
	// Every variable has one type, fixed when it is declared, and starts at that
	// type's zero value: there is no "not set yet".
	var count int
	var name string
	var ready bool
	var total *int // a pointer's zero value is nil
	fmt.Println(count, ready, total)
	fmt.Printf("%q\n", name)

	label := fmt.Sprint(count) // a different type is a different variable
	fmt.Println(label + " items")
}
