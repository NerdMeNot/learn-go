package upgrade

import (
	"errors"
	"signup/cards"
)

type charger interface {
	Charge(cents int) error
}

type Upgrader struct {
	Cards charger
}

func (u *Upgrader) ToPro() string {
	err := u.Cards.Charge(900)
	switch {
	case err == nil:
		return "you're on Pro"
	case errors.Is(err, cards.ErrDeclined):
		return "your card was declined, try another one"
	default:
		return "we don't know if that went through. please DON'T click again"
	}
}
