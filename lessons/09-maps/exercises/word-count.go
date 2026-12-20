package words

// Count returns how many times each word appears in text. Words are separated
// by spaces or newlines (strings.Fields splits on them), and case does not
// matter: "Go go GO" is three of "go". An empty text gives an empty map.
func Count(text string) map[string]int {
	panic("TODO: make a map, then for each word in strings.Fields(text), add 1 to counts[strings.ToLower(word)]")
}
