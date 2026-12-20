package span

// Range is a span of positions in a text, from Start up to (not including) End.
type Range struct{ Start, End int }

// NewRange returns a Range from start to end, swapping them if they come the wrong way
// round. Callers that only read the result should pay no heap allocation: keep it small
// enough to inline, and leave out defer.
func NewRange(start, end int) *Range {
	panic("TODO: return &Range{...}, with start and end swapped if start > end")
}

// Len is the number of positions in r.
func (r *Range) Len() int { return r.End - r.Start }
