package notify

import "fmt"

// Mailer is all Announce needs from an email service.
type Mailer interface {
	Send(to, subject string) error
}

type User struct {
	Email     string
	WantsNews bool
}

// Announce sends subject to every user who wants news, in order, and
// returns how many it sent. It stops at the first error and returns it
// wrapped with the address: "announce: <email>: <the error>".
func Announce(m Mailer, users []User, subject string) (int, error) {
	sent := 0
	for _, u := range users {
		if !u.WantsNews {
			continue
		}
		if err := m.Send(u.Email, subject); err != nil {
			return sent, fmt.Errorf("announce: %s: %w", u.Email, err)
		}
		sent++
	}
	return sent, nil
}
