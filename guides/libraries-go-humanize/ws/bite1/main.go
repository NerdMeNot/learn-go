// humanize.Time cuts the number off instead of rounding it, and it reads the
// clock after you made your time. RelTime with your own "now" does neither.
package main

import (
	"fmt"
	"time"

	"github.com/dustin/go-humanize"
)

func main() {
	fmt.Println("a time three hours before and after now, with Time():")
	fmt.Println("  ", humanize.Time(time.Now().Add(-3*time.Hour)))
	fmt.Println("  ", humanize.Time(time.Now().Add(3*time.Hour)))

	fmt.Println("\nthe same, with one now handed to RelTime:")
	now := time.Now()
	fmt.Println("  ", humanize.RelTime(now.Add(-3*time.Hour), now, "ago", "from now"))
	fmt.Println("  ", humanize.RelTime(now.Add(3*time.Hour), now, "ago", "from now"))

	fmt.Println("\nand it never rounds up:")
	at := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	for _, ago := range []time.Duration{
		time.Hour + 59*time.Minute,
		23*time.Hour + 59*time.Minute,
		17 * humanize.Month,
		18 * humanize.Month,
	} {
		fmt.Printf("  %-10v %s\n", ago, humanize.RelTime(at.Add(-ago), at, "ago", "from now"))
	}
}
