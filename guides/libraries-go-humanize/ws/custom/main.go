// The two ways to bend the output: your own table of cut-offs for relative
// times, and a pattern string for numbers.
package main

import (
	"fmt"
	"math"
	"time"

	"github.com/dustin/go-humanize"
)

func main() {
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

	// Each row says: below this duration, use this format, with the
	// duration divided by DivBy. Rows must be in ascending order.
	short := []humanize.RelTimeMagnitude{
		{D: time.Minute, Format: "just now", DivBy: 1},
		{D: time.Hour, Format: "%dm %s", DivBy: time.Minute},
		{D: humanize.Day, Format: "%dh %s", DivBy: time.Hour},
		{D: math.MaxInt64, Format: "%dd %s", DivBy: humanize.Day},
	}
	for _, ago := range []time.Duration{20 * time.Second, 5 * time.Minute, 7 * time.Hour, 12 * humanize.Day} {
		fmt.Printf("%-9v default: %-14s short: %s\n", ago,
			humanize.RelTime(now.Add(-ago), now, "ago", "from now"),
			humanize.CustomRelTime(now.Add(-ago), now, "ago", "from now", short))
	}

	fmt.Println()
	fmt.Println(humanize.FormatFloat("#,###.##", 1234567.891))
	fmt.Println(humanize.FormatFloat("#.###,##", 1234567.891))
	fmt.Println(humanize.FormatInteger("#\u202F###,", 1234567))
}
