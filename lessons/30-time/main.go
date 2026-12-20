package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Date(2026, time.November, 28, 15, 30, 0, 0, time.UTC)
	timeout := 90 * time.Second // a time.Duration, counted in nanoseconds
	fmt.Println("timeout:", timeout)

	end := start.Add(timeout)
	fmt.Println("end:", end.Format("2006-01-02 15:04:05")) // the layout is an example time
	fmt.Println("RFC 3339:", end.Format(time.RFC3339))

	xmas, err := time.Parse("2006-01-02", "2026-12-25")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("until Christmas:", xmas.Sub(start))
	fmt.Println("before?", start.Before(xmas))
}
