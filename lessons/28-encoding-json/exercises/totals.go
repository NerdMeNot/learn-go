package payments

import "io"

type Payment struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"` // in cents
}

// Totals reads one JSON payment after another from r (one per line, as in a log
// file) and returns the total in cents for each user. No payments give an empty
// map, not nil. A payment that is not valid JSON is an error.
func Totals(r io.Reader) (map[string]int64, error) {
	panic("TODO: make the map, then loop: dec.Decode(&p) until errors.Is(err, io.EOF)")
}
