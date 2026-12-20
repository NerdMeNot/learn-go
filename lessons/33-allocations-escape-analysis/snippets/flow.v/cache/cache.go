package cache

type Entry struct {
	Key   string
	Value int
}

var recent []*Entry // the last entries looked up

// Remember stores a pointer to e, so e must outlive the call.
func Remember(e *Entry) {
	recent = append(recent, e)
}

// Lookup builds an Entry and remembers it.
func Lookup(key string) int {
	e := Entry{Key: key, Value: len(key)}
	Remember(&e)
	return e.Value
}
