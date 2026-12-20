package flow

// Tally adds up the numbers in tokens, read in order. Two words are special:
// "skip" ignores the token after it, and "stop" ends the reading at once (the
// rest is ignored). Any other token is a whole number.
//
// Use a switch inside the loop. Remember: a plain break inside a switch
// leaves the switch, not the loop.
func Tally(tokens []string) int {
	panic("TODO: a labelled for loop over tokens, a switch on the token, and strconv.Atoi for the numbers")
}
