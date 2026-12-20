package main

import "fmt"

type Alarm struct {
	at     string
	snooze int
	label  string
}

// Config holds the settings a caller may change.
type Config struct {
	Snooze int // minutes; 0 means "the usual 9"
	Label  string
}

func NewAlarm(at string, cfg Config) *Alarm {
	if cfg.Snooze == 0 {
		cfg.Snooze = 9
	}
	return &Alarm{at: at, snooze: cfg.Snooze, label: cfg.Label}
}

func main() {
	work := NewAlarm("07:00", Config{})
	gym := NewAlarm("06:00", Config{Snooze: 5, Label: "gym"})

	fmt.Printf("%s snooze=%d label=%q\n", work.at, work.snooze, work.label)
	fmt.Printf("%s snooze=%d label=%q\n", gym.at, gym.snooze, gym.label)
}
