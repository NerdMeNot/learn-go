package main

import (
	"bytes"
	"fmt"
	"time"
)

func main() {
	// time.Date returns a value. Copies are independent, and that is fine:
	// time.Time's methods return new values instead of changing the old one.
	t := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	later := t.Add(time.Hour)
	fmt.Println("t:", t.Format(time.Kitchen), "later:", later.Format(time.Kitchen))

	// bytes.NewBufferString returns a pointer. Everyone who has it writes to one buffer.
	b := bytes.NewBufferString("hello")
	alias := b
	alias.WriteString(", world")
	fmt.Println("b:", b.String())
}
