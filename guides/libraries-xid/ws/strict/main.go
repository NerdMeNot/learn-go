// The README says a valid xid is 20 characters from 0-9 and a-v. Does FromString agree?
package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/rs/xid"
)

func main() {
	readme := regexp.MustCompile(`^[0-9a-v]{20}$`)
	good := xid.New().String()

	candidates := []struct{ what, s string }{
		{"a real one", good},
		{"the same one, upper case", strings.ToUpper(good)},
		{"one character short", good[:19]},
		{"has a w in it", good[:10] + "w" + good[11:]},
		{"last letter changed to a", good[:19] + "a"},
		{"last letter changed to g", good[:19] + "g"},
		{"last letter changed to 0", good[:19] + "0"},
	}
	fmt.Printf("%-28s %-22s %s\n", "", "README regexp matches", "FromString")
	for _, c := range candidates {
		_, err := xid.FromString(c.s)
		verdict := "ok"
		if err != nil {
			verdict = err.Error()
		}
		fmt.Printf("%-28s %-22v %s\n", c.what, readme.MatchString(c.s), verdict)
	}

	// Try every letter in the alphabet as the last character.
	var accepted []string
	for _, c := range "0123456789abcdefghijklmnopqrstuv" {
		if _, err := xid.FromString(good[:19] + string(c)); err == nil {
			accepted = append(accepted, string(c))
		}
	}
	fmt.Printf("\nof the 32 possible last characters, FromString accepts %d: %s\n",
		len(accepted), strings.Join(accepted, " "))
}
