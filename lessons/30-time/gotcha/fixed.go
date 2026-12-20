package main

import (
	"fmt"
	"time"
)

// stamp writes a time the way the log file wants it: date, then hour, minutes, seconds.
func stamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05") // 15: the hour on the 24-hour clock
}

func main() {
	opened := time.Date(2026, time.November, 28, 9, 15, 0, 0, time.UTC)
	closed := time.Date(2026, time.November, 28, 15, 30, 0, 0, time.UTC)
	fmt.Println("opened:", stamp(opened))
	fmt.Println("closed:", stamp(closed))
}
