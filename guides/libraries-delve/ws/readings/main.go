package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	n := flag.Int("n", 100, "how many readings")
	flag.Parse()
	readings := make([]int, 0, *n)
	for i := range *n {
		readings = append(readings, i)
	}
	note := strings.Repeat("abc ", 20)
	fmt.Println(len(readings), len(note))
}
