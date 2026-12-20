// The TypeScript habit: a union of literals, and a switch the compiler checks.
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
