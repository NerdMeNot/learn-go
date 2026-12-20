package main

import (
	"fmt"
	"sort"
)

// byLength satisfies sort.Interface: Len, Less and Swap.
type byLength []string

func (s byLength) Len() int           { return len(s) }
func (s byLength) Less(i, j int) bool { return len(s[i]) < len(s[j]) }
func (s byLength) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func main() {
	words := []string{"socket", "go", "plug", "interface"}
	sort.Sort(byLength(words))
	fmt.Println("by length:", words)
}
