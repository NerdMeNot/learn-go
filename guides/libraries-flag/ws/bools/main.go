// The same two settings, typed two ways.
package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	for _, line := range []string{
		"-notify=false -to sam",
		"-notify false -to sam",
	} {
		fs := flag.NewFlagSet("deploy", flag.ExitOnError)
		notify := fs.Bool("notify", true, "email people afterwards")
		to := fs.String("to", "everyone", "who gets the email")
		fs.Parse(strings.Fields(line))

		fmt.Println("typed:    ", line)
		fmt.Printf("notify=%t to=%s left over=%q\n\n", *notify, *to, fs.Args())
	}
}
