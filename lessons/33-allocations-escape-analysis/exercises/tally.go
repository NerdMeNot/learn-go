package tally

// Tally counts how often each of a fixed set of words appears.
type Tally struct {
	index  map[string]int // word -> position in counts
	counts []int
}

// New makes a Tally for the given words.
func New(words ...string) *Tally {
	t := &Tally{index: make(map[string]int, len(words)), counts: make([]int, len(words))}
	for i, w := range words {
		t.index[w] = i
	}
	return t
}

// Add counts the known words in text. Words are separated by spaces;
// words that aren't known are skipped. Add must not allocate.
func (t *Tally) Add(text []byte) {
	panic("TODO: split on ' ' by hand; look each word up with t.index[string(word)]")
}

// Count says how many times word was seen.
func (t *Tally) Count(word string) int {
	i, ok := t.index[word]
	if !ok {
		return 0
	}
	return t.counts[i]
}
