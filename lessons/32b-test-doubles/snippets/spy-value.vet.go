package main

import "fmt"

type Mailer interface {
	Send(to, subject string) error
}

type spyMailer struct{ sent []string }

func (s spyMailer) Send(to, subject string) error {
	s.sent = append(s.sent, to)
	return nil
}

func main() {
	spy := spyMailer{}
	var m Mailer = spy
	m.Send("ana@example.com", "Welcome!")
	fmt.Println("mails sent:", len(spy.sent))
}
