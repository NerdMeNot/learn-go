package main

import (
	"fmt"
	"time"
)

func main() {
	// year, month, day, hour, minute, second, nanosecond, time zone
	added := time.Date(2026, time.March, 7, 9, 30, 0, 0, time.UTC)
	due := added.Add(48 * time.Hour)

	fmt.Println("added:", added)
	fmt.Println("due:  ", due)
	fmt.Println("gap:  ", due.Sub(added))
	fmt.Println("due after added?", due.After(added))
}
