package words

// Entry is a word and how many times it appeared.
type Entry struct {
	Word  string
	Count int
}

// Top returns the n most frequent words in counts, most frequent first. Words
// with the same count come in alphabetical order, so the result never depends on
// the map's iteration order. If n is larger than the number of words, Top
// returns them all. counts must not be changed.
func Top(counts map[string]int, n int) []Entry {
	panic("TODO: collect the entries from the map, slices.SortFunc them with cmp.Or(count descending, word ascending), then keep the first n")
}
