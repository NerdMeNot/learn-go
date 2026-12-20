package rows

import (
	"encoding/csv"
	"io"
)

// Count returns the number of data rows in a CSV file with a header line.
func Count(r io.Reader) (int, error) {
	records, err := csv.NewReader(r).ReadAll()
	if err != nil || len(records) == 0 {
		return 0, err
	}
	return len(records) - 1, nil
}
