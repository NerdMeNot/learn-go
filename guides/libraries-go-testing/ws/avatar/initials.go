// Package avatar makes the letters for the round picture next to a user's name.
package avatar

import "strings"

// Initials takes the first letter of each word: "Ada Lovelace" gives "AL".
func Initials(name string) string {
	out := ""
	for _, word := range strings.Fields(name) {
		out += word[:1]
	}
	return out
}
