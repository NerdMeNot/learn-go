package payments

import (
	"encoding/json"
	"errors"
	"io"
)

type Payment struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"` // in cents
}

// Totals reads one JSON payment after another from r (one per line, as in a log
// file) and returns the total in cents for each user. No payments give an empty
// map, not nil. A payment that is not valid JSON is an error.
func Totals(r io.Reader) (map[string]int64, error) {
	totals := map[string]int64{}
	dec := json.NewDecoder(r)
	for {
		var p Payment
		err := dec.Decode(&p)
		if errors.Is(err, io.EOF) {
			return totals, nil
		}
		if err != nil {
			return nil, err
		}
		totals[p.User] += p.Amount
	}
}
