package group

// ByLength groups words by their length in bytes, keeping each group in the
// order the words came in: ["go", "is", "fun"] gives {2: ["go", "is"], 3: ["fun"]}.
// It always returns a map the caller can add to, even for no words.
func ByLength(words []string) map[int][]string {
	panic("TODO: make the map first; append each word to groups[len(word)] (append works on a nil slice)")
}
