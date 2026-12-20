// The Java habit: an enum is a closed set, and the switch covers it.
package main

import "fmt"

type Level int

const (
	Low Level = iota
	Medium
	High
)

func label(l Level) string {
	switch l {
	case Low:
		return "low"
	case Medium:
		return "medium"
	}
	return "?"
}

func main() {
	for l := Low; l <= High; l++ {
		fmt.Println(l, label(l))
	}
	var l Level = 7
	fmt.Println(l, label(l))
}
