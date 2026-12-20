package main

import (
	"fmt"
	"strings"
)

// History needs no NewHistory: its zero value is an empty history.
type History struct {
	lines []string
}

func (h *History) Add(line string) { h.lines = append(h.lines, line) }

func main() {
	var b strings.Builder // from the standard library, ready as it is
	b.WriteString("wake ")
	b.WriteString("up")
	fmt.Println(b.String())

	var h History // ours, ready as it is
	h.Add("07:00 rang")
	h.Add("07:09 rang again")
	fmt.Println(len(h.lines), h.lines)
}
