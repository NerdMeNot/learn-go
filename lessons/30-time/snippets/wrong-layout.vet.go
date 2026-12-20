package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, time.March, 7, 15, 4, 5, 0, time.UTC)
	fmt.Println(t.Format("YYYY-MM-DD hh:mm")) // letters from other languages: copied as text
	fmt.Println(t.Format("2026-03-07"))       // an example date that is not the reference one
	fmt.Println(t.Format("2006-02-01"))       // day and month swapped

	// Parsing with the swapped layout: no error, the wrong date.
	p, err := time.Parse("2006-02-01", "2026-03-07")
	fmt.Println(p.Format("January 2"), err)
}
