package main

import (
	"fmt"
	"sort"
)

type byLength []string

func (s byLength) Len() int           { return len(s) }
func (s byLength) Less(i, j int) bool { return len(s[i]) < len(s[j]) }
func (s byLength) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// reverse embeds a sort.Interface. Len and Swap are promoted from whatever
// it holds; Less is overridden. sort.Reverse is written the same way.
type reverse struct {
	sort.Interface
}

func (r reverse) Less(i, j int) bool { return r.Interface.Less(j, i) }

func main() {
	words := []string{"socket", "go", "plug", "interface"}
	sort.Sort(reverse{byLength(words)})
	fmt.Println("longest first:", words)
}
