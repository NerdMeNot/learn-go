package main

import "fmt"

type Alarm struct {
	at     string
	snooze int
}

// An Option is a function that changes one setting.
type Option func(*Alarm)

func WithSnooze(minutes int) Option {
	return func(a *Alarm) { a.snooze = minutes }
}

func NewAlarm(at string, opts ...Option) *Alarm {
	a := &Alarm{at: at, snooze: 9} // the usual settings first
	for _, opt := range opts {
		opt(a) // then each change the caller asked for
	}
	return a
}

func main() {
	work := NewAlarm("07:00")
	exam := NewAlarm("06:00", WithSnooze(0))

	fmt.Println(work.at, work.snooze)
	fmt.Println(exam.at, exam.snooze)
}
