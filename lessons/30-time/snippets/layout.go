package main

import (
	"fmt"
	"time"
)

func main() {
	due := time.Date(2026, time.March, 9, 16, 5, 0, 0, time.UTC)

	fmt.Println(due.Format("2006-01-02 15:04"))
	fmt.Println(due.Format("02/01/2006"))     // day first
	fmt.Println(due.Format("Jan 2, 2006"))    // month as a word
	fmt.Println(due.Format("Monday 3:04 PM")) // 12-hour clock
	fmt.Println(due.Format(time.RFC3339))     // a ready-made layout
}
