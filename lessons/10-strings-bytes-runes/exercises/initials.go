package text

// Initials returns the first letter of each word in name, upper-cased:
// "ada lovelace" gives "AL", and "élodie žák" gives "ÉŽ". Words are separated
// by spaces (strings.Fields). An empty name gives "".
func Initials(name string) string {
	panic("TODO: for each word, take its first rune (not its first byte), unicode.ToUpper it, and add it to a strings.Builder")
}
