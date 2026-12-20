// Five questions where the standard library and x/text give different answers.
package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/collate"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/unicode/norm"
)

func main() {
	show := func(label string, value any) { fmt.Printf("  %-34s %v\n", label, value) }

	fmt.Println("upper-casing")
	show(`strings.ToUpper("istanbul")`, strings.ToUpper("istanbul"))
	show(`Upper(language.Turkish)`, cases.Upper(language.Turkish).String("istanbul"))
	show(`strings.ToUpper("straße")`, strings.ToUpper("straße"))
	show(`Upper(language.German)`, cases.Upper(language.German).String("straße"))

	// The same word, typed two ways: one é, or an e followed by a combining accent.
	one, two := "caf\u00e9", "cafe\u0301"
	fmt.Println("\ncafé, typed two ways")
	show("one == two", one == two)
	show("len(one), len(two)", fmt.Sprint(len(one), " ", len(two)))
	show("NFC(one) == NFC(two)", norm.NFC.String(one) == norm.NFC.String(two))

	words := []string{"zebra", "ärger", "apple", "öl", "Zoo"}
	byteOrder := slices.Clone(words)
	sort.Strings(byteOrder)
	english := slices.Clone(words)
	collate.New(language.English).SortStrings(english)
	swedish := slices.Clone(words)
	collate.New(language.Swedish).SortStrings(swedish)
	fmt.Println("\nsorting", words)
	show("sort.Strings", byteOrder)
	show("collate, English", english)
	show("collate, Swedish", swedish)

	fmt.Println("\nthe number 1234567.5, printed for")
	for _, tag := range []language.Tag{language.English, language.German, language.Hindi} {
		show(tag.String(), message.NewPrinter(tag).Sprintf("%.1f", 1234567.5))
	}

	// "日本語" saved as Shift JIS by an old program: these are its six bytes.
	legacy := "\x93\xfa\x96\x7b\x8c\xea"
	text, err := japanese.ShiftJIS.NewDecoder().String(legacy)
	fmt.Printf("\nShift JIS bytes %q decode to %s (error: %v)\n", legacy, text, err)
}
