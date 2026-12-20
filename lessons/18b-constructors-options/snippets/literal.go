package main

import "fmt"

type Alarm struct {
	at     string
	snooze int // minutes
}

func main() {
	work := Alarm{at: "07:00", snooze: 9}
	gym := Alarm{at: "06:00"} // forgot the snooze

	fmt.Println(work.at, work.snooze)
	fmt.Println(gym.at, gym.snooze)
}
