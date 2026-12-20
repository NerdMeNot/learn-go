package main

import "fmt"

// Go's "enum": a named integer type and constants numbered by iota.
type Status int

const (
	Active Status = iota
	Suspended
	Closed
)

func (s Status) String() string {
	switch s {
	case Active:
		return "active"
	case Suspended:
		return "suspended"
	}
	// Closed was added later, and nothing made this switch handle it.
	return fmt.Sprintf("Status(%d)", int(s))
}

func main() {
	fmt.Println(Active, Suspended, Closed)

	// Any int converts to a Status, valid or not.
	s := Status(42)
	fmt.Println(s)
}
