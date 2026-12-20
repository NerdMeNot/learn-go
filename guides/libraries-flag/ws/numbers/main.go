// A month number, read by an Int flag and by a Func flag that uses strconv.Atoi.
package main

import (
	"flag"
	"fmt"
	"io"
	"strconv"
)

func main() {
	for _, typed := range []string{"10", "010", "08"} {
		fs := flag.NewFlagSet("report", flag.ContinueOnError)
		fs.SetOutput(io.Discard) // we print the errors ourselves
		month := fs.Int("month", 1, "month to report on")

		var decimal int
		fs.Func("decimal", "month, always in base 10", func(s string) (err error) {
			decimal, err = strconv.Atoi(s)
			return err
		})

		if err := fs.Parse([]string{"-month", typed}); err != nil {
			fmt.Printf("-month %-4s %v\n", typed, err)
		} else {
			fmt.Printf("-month %-4s %d\n", typed, *month)
		}
		if err := fs.Parse([]string{"-decimal", typed}); err == nil {
			fmt.Printf("-decimal %-2s %d\n", typed, decimal)
		}
	}
}
