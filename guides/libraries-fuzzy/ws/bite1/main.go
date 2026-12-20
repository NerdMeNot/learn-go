package main

import (
	"fmt"
	"strings"

	"github.com/sahilm/fuzzy"
)

func main() {
	m := fuzzy.Find("ve", []string{"naïve café"})[0]
	fmt.Println("MatchedIndexes:", m.MatchedIndexes)

	// The README's loop: walk the string a byte at a time.
	var readme strings.Builder
	for i := 0; i < len(m.Str); i++ {
		if i == m.MatchedIndexes[0] || i == m.MatchedIndexes[1] {
			readme.WriteString("[" + string(m.Str[i]) + "]")
		} else {
			readme.WriteString(string(m.Str[i]))
		}
	}
	fmt.Println("README loop: ", readme.String())

	// The other obvious loop: treat the numbers as positions in the runes.
	runes := []rune(m.Str)
	for _, i := range m.MatchedIndexes {
		runes[i] = '*'
	}
	fmt.Println("rune indexes:", string(runes))

	// Offsets into the string itself: range hands out exactly those.
	var right strings.Builder
	for i, r := range m.Str {
		if i == m.MatchedIndexes[0] || i == m.MatchedIndexes[1] {
			right.WriteString("[" + string(r) + "]")
		} else {
			right.WriteRune(r)
		}
	}
	fmt.Println("range loop:  ", right.String())
}
