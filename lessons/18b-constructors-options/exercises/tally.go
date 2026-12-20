package tally

// Tally counts things by name. Its zero value must be ready to use:
//
//	var t Tally
//	t.Add("go")
type Tally struct {
	counts map[string]int
	total  int
}

// Add counts one more name.
func (t *Tally) Add(name string) {
	panic("TODO: make t.counts if it is nil, then count name and add 1 to the total")
}

// Count says how many times name was added. It must work on a zero Tally too.
func (t *Tally) Count(name string) int {
	panic("TODO: read from the map (reading a nil map is fine)")
}

// Total is the number of Add calls.
func (t *Tally) Total() int { return t.total }
