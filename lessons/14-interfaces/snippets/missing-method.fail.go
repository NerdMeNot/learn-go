package main

import "fmt"

type Sender interface {
	Send(msg string) string
}

type Letter struct{ Address string }

func (l Letter) Post(msg string) string { return "letter to " + l.Address + ": " + msg }

func remind(s Sender) {
	fmt.Println(s.Send("rent is due"))
}

func main() {
	remind(Letter{"12 High Street"})
}
