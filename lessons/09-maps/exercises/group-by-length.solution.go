package group

// ByLength groups words by their length in bytes, keeping each group in the
// order the words came in: ["go", "is", "fun"] gives {2: ["go", "is"], 3: ["fun"]}.
// It always returns a map the caller can add to, even for no words.
func ByLength(words []string) map[int][]string {
	groups := map[int][]string{}
	for _, w := range words {
		groups[len(w)] = append(groups[len(w)], w)
	}
	return groups
}
