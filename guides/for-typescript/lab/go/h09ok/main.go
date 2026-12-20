// The Go way: a String method, a check for values outside the list,
// and a default case that says so.
package main

import "fmt"

type Level int

const (
	Low Level = iota
	Medium
	High
)

func (l Level) String() string {
	switch l {
	case Low:
		return "low"
	case Medium:
		return "medium"
	case High:
		return "high"
	default:
		return fmt.Sprintf("Level(%d)", int(l))
	}
}

func (l Level) Valid() bool { return l >= Low && l <= High }

func main() {
	for l := Low; l <= High; l++ {
		fmt.Println(l)
	}
	var l Level = 7
	fmt.Println(l, l.Valid())
}
