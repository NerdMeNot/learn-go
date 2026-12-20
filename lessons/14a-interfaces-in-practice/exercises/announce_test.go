package notify

import (
	"errors"
	"slices"
	"testing"
)

// fakeMailer records every address it is asked to send to, and fails for
// the one in failFor.
type fakeMailer struct {
	sentTo  []string
	failFor string
}

var errBounced = errors.New("bounced")

func (f *fakeMailer) Send(to, subject string) error {
	if to == f.failFor {
		return errBounced
	}
	f.sentTo = append(f.sentTo, to)
	return nil
}

var users = []User{
	{"ana@example.com", true},
	{"bo@example.com", false},
	{"cy@example.com", true},
	{"di@example.com", true},
}

func TestSendsOnlyToThoseWhoWantNews(t *testing.T) {
	m := &fakeMailer{}
	n, err := Announce(m, users, "Go 1.27")
	want := []string{"ana@example.com", "cy@example.com", "di@example.com"}
	if err != nil || n != 3 || !slices.Equal(m.sentTo, want) {
		t.Errorf("Announce = %d, %v; sent to %v; want 3, nil; %v", n, err, m.sentTo, want)
	}
}

func TestStopsAtTheFirstError(t *testing.T) {
	m := &fakeMailer{failFor: "cy@example.com"}
	n, err := Announce(m, users, "Go 1.27")
	if n != 1 || !slices.Equal(m.sentTo, []string{"ana@example.com"}) {
		t.Errorf("Announce sent %d (%v), want 1 (only ana)", n, m.sentTo)
	}
	if !errors.Is(err, errBounced) || err.Error() != "announce: cy@example.com: bounced" {
		t.Errorf("err = %v, want announce: cy@example.com: bounced, wrapping errBounced", err)
	}
}

func TestNoUsers(t *testing.T) {
	m := &fakeMailer{}
	if n, err := Announce(m, nil, "Go 1.27"); n != 0 || err != nil || m.sentTo != nil {
		t.Errorf("Announce(nil) = %d, %v, sent to %v; want 0, nil, nothing", n, err, m.sentTo)
	}
}
