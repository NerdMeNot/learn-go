package main

import "fmt"

type Alarm struct{ snooze int }

type Config struct {
	Snooze int // minutes; 0 means "the usual 9"
}

func NewAlarm(cfg Config) *Alarm {
	if cfg.Snooze == 0 {
		cfg.Snooze = 9
	}
	return &Alarm{snooze: cfg.Snooze}
}

func main() {
	exam := NewAlarm(Config{Snooze: 0}) // no snoozing today!
	fmt.Println("snooze minutes:", exam.snooze)
}
