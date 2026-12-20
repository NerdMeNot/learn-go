package main

import "fmt"

type Sender interface {
	Send(msg string) string
}

type Previewer interface {
	Preview() string
}

// PreviewSender asks for everything in both.
type PreviewSender interface {
	Sender
	Previewer
}

type Email struct{ To string }

func (e Email) Send(msg string) string { return "sent to " + e.To + ": " + msg }
func (e Email) Preview() string        { return "draft for " + e.To }

func main() {
	var p PreviewSender = Email{"ana@example.com"}
	fmt.Println(p.Preview())
	fmt.Println(p.Send("rent is due"))
}
