package main

import (
	"fmt"
	"time"

	"github.com/jszwec/csvutil"
)

type Customer struct {
	Name   string    `csv:"name"`
	Email  string    `csv:"email"`
	Joined time.Time `csv:"joined"`
	Seats  int       `csv:"seats,omitempty"`
}

const sheet = `name,email,joined,seats,notes
Ada,ada@example.com,2026-03-04T09:00:00Z,3,met at a conference
Grace,grace@example.com,2026-04-01T09:00:00Z,,
`

func main() {
	var customers []Customer
	if err := csvutil.Unmarshal([]byte(sheet), &customers); err != nil {
		fmt.Println("error:", err)
		return
	}
	for _, c := range customers {
		fmt.Printf("%+v\n", c)
	}

	customers[1].Seats = 5
	out, err := csvutil.Marshal(customers)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Print(string(out))
}
