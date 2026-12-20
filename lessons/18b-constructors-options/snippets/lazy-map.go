package main

import "fmt"

type Snoozes struct {
	byDay map[string]int
}

func (s *Snoozes) Add(day string) {
	if s.byDay == nil {
		s.byDay = map[string]int{} // make the map the first time it is needed
	}
	s.byDay[day]++
}

func main() {
	var s Snoozes
	s.Add("mon")
	s.Add("mon")
	fmt.Println("monday so far:", s.byDay["mon"])
}
