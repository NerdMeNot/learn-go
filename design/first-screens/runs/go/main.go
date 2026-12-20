package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	workers := flag.Int("workers", 8, "how many links to check at once")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: linkcheck [-workers n] path")
		os.Exit(2)
	}
	fmt.Printf("checking %s with %d workers\n", flag.Arg(0), *workers)
}
