// Turning a time, a size and a few numbers into something a person would say.
package main

import (
	"fmt"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/dustin/go-humanize/english"
)

func main() {
	// humanize.Time(t) compares t with time.Now(). RelTime takes the "now"
	// as an argument, so the output here is the same every time you run it.
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

	fmt.Println("when did it happen?")
	for _, ago := range []time.Duration{
		45 * time.Second,
		119 * time.Minute,
		26 * time.Hour,
		20 * humanize.Day,
	} {
		fmt.Printf("  %-8v %s\n", ago, humanize.RelTime(now.Add(-ago), now, "ago", "from now"))
	}
	fmt.Println("  and in three days:", humanize.RelTime(now.Add(3*humanize.Day), now, "ago", "from now"))

	fmt.Println("\nhow big is it?")
	const size = 82854982
	fmt.Println("  Bytes: ", humanize.Bytes(size))
	fmt.Println("  IBytes:", humanize.IBytes(size))

	fmt.Println("\nand the small stuff")
	fmt.Println("  Comma:  ", humanize.Comma(1234567))
	fmt.Println("  Ordinal:", humanize.Ordinal(193))
	fmt.Println("  Plural: ", english.Plural(1, "file", ""), "and", english.Plural(3, "file", ""))
}
