package main

import "fmt"

type Mailer interface {
	Send(to, subject string) error
}

func Welcome(m Mailer, users []string) {
	for _, u := range users {
		m.Send(u, "Welcome!")
	}
}

// A spy for a test: it records who was sent mail.
type spyMailer struct{ sent []string }

func (s spyMailer) Send(to, subject string) error {
	s.sent = append(s.sent, to)
	return nil
}

func main() {
	spy := spyMailer{}
	Welcome(spy, []string{"ana@example.com", "bo@example.com"})
	fmt.Println("mails sent:", len(spy.sent))
}
