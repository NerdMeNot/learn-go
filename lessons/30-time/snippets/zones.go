package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, time.November, 28, 15, 30, 0, 0, time.UTC)
	for _, name := range []string{"America/New_York", "Asia/Kolkata", "Australia/Sydney"} {
		loc, err := time.LoadLocation(name)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(t.In(loc).Format("2006-01-02 15:04 MST -07:00"), name)
	}
	_, err := time.LoadLocation("Europe/Atlantis")
	fmt.Println("error:", err)

	zone, offset := t.Local().Zone()
	fmt.Println("Local in this container:", zone, offset)
}
