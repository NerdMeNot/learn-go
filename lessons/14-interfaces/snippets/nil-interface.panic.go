package main

import "fmt"

type Sender interface {
	Send(msg string) string
}

type Reminder struct {
	Via Sender // never set
}

func main() {
	var r Reminder
	fmt.Println("sender set?", r.Via != nil)
	fmt.Println(r.Via.Send("rent is due"))
}
