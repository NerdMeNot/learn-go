package main

import "fmt"

type Sender interface {
	Send(msg string) string
}

type Email struct{ To string }
type Text struct{ Number string }

func (e Email) Send(msg string) string { return "email to " + e.To + ": " + msg }
func (t Text) Send(msg string) string  { return "text to " + t.Number + ": " + msg }

func remind(s Sender) {
	fmt.Println(s.Send("rent is due"))
}

func main() {
	remind(Email{"ana@example.com"})
	remind(Text{"555-0101"})
}
