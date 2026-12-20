package main

import (
	"errors"
	"fmt"
)

type Alarm struct {
	at     string
	snooze int
}

func NewAlarm(at string) (*Alarm, error) {
	if at == "" {
		return nil, errors.New("alarm: no time given")
	}
	return &Alarm{at: at, snooze: 9}, nil
}

func main() {
	a, err := NewAlarm("07:00")
	fmt.Println(a.at, a.snooze, err)

	a, err = NewAlarm("")
	fmt.Println(a, err)
}
