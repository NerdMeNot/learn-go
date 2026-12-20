package flow

import "strconv"

// Tally adds up the numbers in tokens, read in order. Two words are special:
// "skip" ignores the token after it, and "stop" ends the reading at once (the
// rest is ignored). Any other token is a whole number.
//
// Use a switch inside the loop. Remember: a plain break inside a switch
// leaves the switch, not the loop.
func Tally(tokens []string) int {
	total := 0
	skip := false
loop:
	for _, tok := range tokens {
		if skip {
			skip = false
			continue
		}
		switch tok {
		case "skip":
			skip = true
		case "stop":
			break loop
		default:
			if n, err := strconv.Atoi(tok); err == nil {
				total += n
			}
		}
	}
	return total
}
