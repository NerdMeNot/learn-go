// "Remove the accents" with norm.NFD, runes.Remove and norm.NFC, and what it leaves behind.
package main

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func main() {
	strip := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

	// Letters that are not "a letter plus an accent" never split, so they need your own answer.
	fixup := strings.NewReplacer("ø", "o", "Ø", "O", "ł", "l", "Ł", "L", "æ", "ae", "Æ", "AE", "đ", "d", "Đ", "D", "ß", "ss")

	fmt.Printf("%-14s %-14s %s\n", "input", "after strip", "and a replacer")
	for _, s := range []string{"Crème brûlée", "Søren", "Łukasz", "Ærø", "straße", "Đà Nẵng"} {
		stripped, _, err := transform.String(strip, s)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("%-14s %-14s %s\n", s, stripped, fixup.Replace(stripped))
	}
}
