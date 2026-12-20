package main

import (
	"fmt"

	"github.com/brianvoe/gofakeit/v7"
)

// Account has no fake tags, and one field that starts with a lowercase letter.
type Account struct {
	Name    string
	Age     int
	Balance float64
	Active  bool
	note    string
}

func main() {
	faker := gofakeit.New(7)
	for range 3 {
		var a Account
		if err := faker.Struct(&a); err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Printf("%+v\n", a)
	}
}
