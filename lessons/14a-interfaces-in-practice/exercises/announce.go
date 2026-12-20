package notify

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
	panic("TODO: loop over users, skip those who don't want news, call m.Send, wrap errors with %w")
}
