package main

import "fmt"

type Sender interface {
	Send(msg string) string
}

type Email struct{ To string }

func (e *Email) Send(msg string) string { return "email to " + e.To + ": " + msg }

func show(label string, s Sender) {
	v := fmt.Sprint(s) // the value as text
	fmt.Printf("%-13s type: %-12T value: %-18s == nil: %v\n", label, s, v, s == nil)
}

func main() {
	var s Sender // nothing in it
	show("empty", s)

	s = &Email{"ana@example.com"}
	show("an *Email", s)

	var p *Email // a nil pointer...
	s = p        // ...put into the interface
	show("a nil *Email", s)
}
