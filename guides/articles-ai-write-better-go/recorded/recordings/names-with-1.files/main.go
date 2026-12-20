package main

import (
	"fmt"
	"os"
)

func main() {
	names, err := LoadNames("names.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, name := range names {
		fmt.Println(name)
	}
}
