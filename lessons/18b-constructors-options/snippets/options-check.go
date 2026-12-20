package main

import (
	"errors"
	"fmt"
)

type Alarm struct{ snooze int }

// Now an Option can also say no.
type Option func(*Alarm) error

var errBadSnooze = errors.New("snooze cannot be negative")

func WithSnooze(minutes int) Option {
	return func(a *Alarm) error {
		if minutes < 0 {
			return errBadSnooze
		}
		a.snooze = minutes
		return nil
	}
}

func NewAlarm(opts ...Option) (*Alarm, error) {
	a := &Alarm{snooze: 9}
	for _, opt := range opts {
		if err := opt(a); err != nil {
			return nil, fmt.Errorf("new alarm: %w", err)
		}
	}
	return a, nil
}

func main() {
	a, err := NewAlarm(WithSnooze(5))
	fmt.Println(a.snooze, err)

	a, err = NewAlarm(WithSnooze(-1))
	fmt.Println(a, err)
}
