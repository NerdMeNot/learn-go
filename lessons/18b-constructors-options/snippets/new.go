package main

import "fmt"

type Alarm struct {
	at     string
	snooze int
}

// NewAlarm is the one place that knows the usual snooze.
func NewAlarm(at string) *Alarm {
	return &Alarm{at: at, snooze: 9}
}

func main() {
	work := NewAlarm("07:00")
	gym := NewAlarm("06:00")

	fmt.Println(work.at, work.snooze)
	fmt.Println(gym.at, gym.snooze)
}
