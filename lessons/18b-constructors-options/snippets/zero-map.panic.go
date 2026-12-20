package main

import "fmt"

// Snoozes counts how often you snoozed, day by day.
type Snoozes struct {
	byDay map[string]int
}

func (s *Snoozes) Add(day string) { s.byDay[day]++ }

func main() {
	var s Snoozes
	fmt.Println("monday so far:", s.byDay["mon"]) // reading works
	s.Add("mon")                                  // writing?
}
