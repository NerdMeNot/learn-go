package main

import (
	"fmt"
	"time"

	"github.com/jszwec/csvutil"
)

type Plain struct {
	Name   string    `csv:"name"`
	Joined time.Time `csv:"joined,omitempty"`
}

type Pointer struct {
	Name   string     `csv:"name"`
	Joined *time.Time `csv:"joined"`
}

func main() {
	joined := time.Date(2026, 3, 4, 9, 0, 0, 0, time.UTC)

	out, _ := csvutil.Marshal([]Plain{
		{Name: "Ada", Joined: joined},
		{Name: "Grace"},
	})
	fmt.Print(string(out))

	out, _ = csvutil.Marshal([]Pointer{
		{Name: "Ada", Joined: &joined},
		{Name: "Grace"},
	})
	fmt.Print(string(out))
}
