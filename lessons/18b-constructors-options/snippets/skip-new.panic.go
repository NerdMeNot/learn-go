package main

import "fmt"

type Alarm struct {
	at     string
	snooze int
}

func NewAlarm(at string) *Alarm { return &Alarm{at: at, snooze: 9} }

func (a *Alarm) SnoozesPerHour() int { return 60 / a.snooze }

type Phone struct {
	alarm Alarm
}

func main() {
	fmt.Println(NewAlarm("07:00").SnoozesPerHour())

	var p Phone // NewAlarm never runs for p.alarm
	fmt.Println(p.alarm.SnoozesPerHour())
}
