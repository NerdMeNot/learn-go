package main

import "fmt"

type Order struct {
	ID    int
	Items []string
}

func main() {
	a := Order{1, []string{"tea"}}
	b := Order{1, []string{"tea"}}
	fmt.Println(a == b)
}
