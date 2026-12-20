package main

import "fmt"

type Sender interface {
	Send(msg string) string
}

type Email struct{ To string }
type Text struct{ Number string }

func (e Email) Send(msg string) string { return "email to " + e.To + ": " + msg }
func (t Text) Send(msg string) string  { return "text to " + t.Number + ": " + msg }

func main() {
	friends := []Sender{
		Email{"ana@example.com"},
		Text{"555-0101"},
	}
	for _, s := range friends {
		fmt.Printf("%T  %s\n", s, s.Send("pizza on Friday"))
	}
}
