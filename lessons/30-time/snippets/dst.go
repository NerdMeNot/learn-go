package main

import (
	"fmt"
	"time"
)

func main() {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	// Noon on the day before clocks go forward (8 March 2026 in New York).
	t := time.Date(2026, time.March, 7, 12, 0, 0, 0, ny)
	fmt.Println("start:          ", t)
	fmt.Println("Add(24h):       ", t.Add(24*time.Hour))
	fmt.Println("AddDate(0,0,1): ", t.AddDate(0, 0, 1))
	fmt.Println("hours between:  ", t.AddDate(0, 0, 1).Sub(t))
}
