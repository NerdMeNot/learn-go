package upgrade

import (
	"errors"
	"signup/cards"
	"testing"
)

// answer is a card company that says whatever we need it to say.
type answer struct{ err error }

func (a answer) Charge(int) error { return a.err }

func TestToPro(t *testing.T) {
	tests := []struct {
		name string
		bank answer
		want string
	}{
		{"the bank says yes", answer{nil}, "you're on Pro"},
		{"the bank says no", answer{cards.ErrDeclined}, "your card was declined, try another one"},
		{"the line goes dead", answer{errors.New("connection reset by peer")}, "we don't know if that went through. please DON'T click again"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := Upgrader{Cards: tt.bank}
			got := u.ToPro()
			if got != tt.want {
				t.Fatalf("got  %q\nwant %q", got, tt.want)
			}
			t.Log(got)
		})
	}
}
