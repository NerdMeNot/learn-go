package main

import (
	"errors"
	"fmt"

	"github.com/gocarina/gocsv"
)

type Customer struct {
	Name  string `csv:"name"`
	Email string `csv:"email"`
}

// The export from the other team says "Email", with a capital E.
const input = `name,Email
Ada,ada@example.com
Grace,grace@example.com
`

func main() {
	var customers []Customer
	err := gocsv.UnmarshalString(input, &customers)
	fmt.Println("error:", err)
	for _, c := range customers {
		fmt.Printf("%+v\n", c)
	}

	fmt.Println()
	gocsv.FailIfUnmatchedStructTags = true
	customers = nil
	err = gocsv.UnmarshalString(input, &customers)
	fmt.Println("error:", err)
	fmt.Println("is ErrUnmatchedStructTags:", errors.Is(err, gocsv.ErrUnmatchedStructTags))
}
