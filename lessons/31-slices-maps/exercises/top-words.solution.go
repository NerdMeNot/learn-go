package words

import (
	"cmp"
	"slices"
)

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
	entries := make([]Entry, 0, len(counts))
	for w, c := range counts {
		entries = append(entries, Entry{w, c})
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Word, b.Word))
	})
	return entries[:min(n, len(entries))]
}
